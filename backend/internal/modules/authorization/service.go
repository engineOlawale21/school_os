package authorization

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"schoolos.local/backend/internal/modules/audit"
	"schoolos.local/backend/internal/modules/tenancy"
	"schoolos.local/backend/internal/platform/identifier"
)

var (
	ErrForbidden = errors.New("forbidden")
	ErrConflict  = errors.New("role conflict")
	ErrNotFound  = errors.New("role not found")
)

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid " + e.Field }

type Permission struct {
	Key         string `json:"key"`
	Description string `json:"description"`
}

type Role struct {
	ID          string   `json:"id"`
	Key         string   `json:"key"`
	DisplayName string   `json:"displayName"`
	System      bool     `json:"system"`
	MFARequired bool     `json:"mfaRequired"`
	Permissions []string `json:"permissions"`
}

type Input struct {
	DisplayName string   `json:"displayName"`
	Permissions []string `json:"permissions"`
}

type roleSnapshot struct {
	DisplayName string   `json:"displayName"`
	Permissions []string `json:"permissions"`
}

type roleAuditDetails struct {
	SchoolID string        `json:"schoolId"`
	RoleKey  string        `json:"roleKey"`
	Before   *roleSnapshot `json:"before,omitempty"`
	After    *roleSnapshot `json:"after,omitempty"`
}

type Service struct {
	Audit audit.Service
}

func (s Service) ListPermissions(ctx context.Context, tx pgx.Tx, actor, schoolID string) ([]Permission, error) {
	if err := s.authorizeSchool(ctx, tx, actor, schoolID, "school.roles.read"); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT permission_key AS key,description
		FROM authz.permission_catalog
		WHERE active AND delegable
		ORDER BY permission_key`)
	if err != nil {
		return nil, fmt.Errorf("list delegable permissions: %w", err)
	}
	permissions, err := pgx.CollectRows(rows, pgx.RowToStructByName[Permission])
	if err != nil {
		return nil, fmt.Errorf("scan delegable permissions: %w", err)
	}
	return permissions, nil
}

func (s Service) ListRoles(ctx context.Context, tx pgx.Tx, actor, schoolID string) ([]Role, error) {
	if err := s.authorizeSchool(ctx, tx, actor, schoolID, "school.roles.read"); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT r.id::text, r.role_key AS key, r.display_name, r.is_system AS system,
		r.mfa_required, coalesce(array_agg(rp.permission_key ORDER BY rp.permission_key)
			FILTER (WHERE rp.permission_key IS NOT NULL), ARRAY[]::text[]) AS permissions
		FROM authz.school_roles r
		LEFT JOIN authz.role_permissions rp
		  ON rp.school_id = r.school_id AND rp.role_id = r.id
		WHERE r.school_id = $1 AND r.revoked_at IS NULL
		GROUP BY r.id
		ORDER BY r.is_system DESC, r.role_key`, schoolID)
	if err != nil {
		return nil, fmt.Errorf("list school roles: %w", err)
	}
	roles, err := pgx.CollectRows(rows, pgx.RowToStructByName[Role])
	if err != nil {
		return nil, fmt.Errorf("scan school roles: %w", err)
	}
	if roles == nil {
		roles = []Role{}
	}
	return roles, nil
}

func (Service) UserRequiresMFA(ctx context.Context, tx pgx.Tx, userID string) (bool, error) {
	var required bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1
		FROM tenancy.memberships m
		JOIN tenancy.membership_role_assignments a
		  ON a.school_id=m.school_id AND a.user_id=m.user_id AND a.revoked_at IS NULL
		JOIN authz.school_roles r
		  ON r.school_id=a.school_id AND r.id=a.role_id AND r.revoked_at IS NULL
		WHERE m.user_id=$1 AND m.status='active'
		  AND (
			r.mfa_required
			OR EXISTS (
				SELECT 1
				FROM authz.role_permissions rp
				JOIN authz.permission_catalog p ON p.permission_key=rp.permission_key
				WHERE rp.school_id=r.school_id AND rp.role_id=r.id
				  AND p.active AND p.requires_mfa
			)
		  )
	)`, userID).Scan(&required)
	if err != nil {
		return false, fmt.Errorf("check user MFA policy: %w", err)
	}
	return required, nil
}

// ResolveInvitationRole validates that the exact role referenced by an
// accepted invitation is still active. RLS exposes only that role under the
// invitation token context.
func (Service) ResolveInvitationRole(ctx context.Context, tx pgx.Tx, userID, schoolID, roleID string) (Role, error) {
	var role Role
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
		return role, fmt.Errorf("set invitee role context: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.school_id',$1,true)`, schoolID); err != nil {
		return role, fmt.Errorf("set invited role school context: %w", err)
	}
	err := tx.QueryRow(ctx, `SELECT id::text,role_key,display_name,is_system,mfa_required
		FROM authz.school_roles
		WHERE school_id=$1 AND id=$2 AND revoked_at IS NULL`, schoolID, roleID).
		Scan(&role.ID, &role.Key, &role.DisplayName, &role.System, &role.MFARequired)
	if errors.Is(err, pgx.ErrNoRows) {
		return Role{}, ErrNotFound
	}
	if err != nil {
		return Role{}, fmt.Errorf("resolve invited role: %w", err)
	}
	return role, nil
}

func (s Service) CreateRole(ctx context.Context, tx pgx.Tx, actor, schoolID string, input Input, requestID string) (Role, error) {
	role, keys, err := normalizeInput(input)
	if err != nil {
		return Role{}, err
	}
	if err := s.authorizeSchool(ctx, tx, actor, schoolID, "school.roles.manage"); err != nil {
		return Role{}, err
	}
	mfaRequired, err := s.validateDelegable(ctx, tx, keys)
	if err != nil {
		return Role{}, err
	}
	role.ID = identifier.New()
	role.Key = roleKey(role.DisplayName)
	role.MFARequired = mfaRequired
	role.Permissions = keys
	_, err = tx.Exec(ctx, `INSERT INTO authz.school_roles
		(id,school_id,role_key,display_name,is_system,mfa_required,created_by)
		VALUES ($1,$2,$3,$4,false,$5,$6)`, role.ID, schoolID, role.Key, role.DisplayName, role.MFARequired, actor)
	if err != nil {
		return Role{}, translateWriteError(err)
	}
	if err := s.replacePermissions(ctx, tx, actor, schoolID, role.ID, keys); err != nil {
		return Role{}, err
	}
	if err := s.record(ctx, tx, actor, "identity.role_created", role.ID, roleAuditDetails{
		SchoolID: schoolID,
		RoleKey:  role.Key,
		After:    &roleSnapshot{DisplayName: role.DisplayName, Permissions: keys},
	}, requestID); err != nil {
		return Role{}, err
	}
	return role, nil
}

func (s Service) UpdateRole(ctx context.Context, tx pgx.Tx, actor, schoolID, roleID string, input Input, requestID string) (Role, error) {
	role, keys, err := normalizeInput(input)
	if err != nil {
		return Role{}, err
	}
	if !identifier.Valid(roleID) {
		return Role{}, &ValidationError{Field: "roleId"}
	}
	if err := s.authorizeSchool(ctx, tx, actor, schoolID, "school.roles.manage"); err != nil {
		return Role{}, err
	}
	mfaRequired, err := s.validateDelegable(ctx, tx, keys)
	if err != nil {
		return Role{}, err
	}
	var roleKeyValue, oldDisplayName string
	err = tx.QueryRow(ctx, `SELECT role_key,display_name FROM authz.school_roles
		WHERE school_id=$1 AND id=$2 AND NOT is_system AND revoked_at IS NULL
		FOR UPDATE`, schoolID, roleID).Scan(&roleKeyValue, &oldDisplayName)
	if errors.Is(err, pgx.ErrNoRows) {
		return Role{}, ErrNotFound
	}
	if err != nil {
		return Role{}, fmt.Errorf("lock custom role: %w", err)
	}
	oldPermissions, err := s.rolePermissionKeys(ctx, tx, schoolID, roleID)
	if err != nil {
		return Role{}, err
	}
	_, err = tx.Exec(ctx, `UPDATE authz.school_roles
		SET display_name=$3,mfa_required=$4,updated_at=clock_timestamp()
		WHERE school_id=$1 AND id=$2`, schoolID, roleID, role.DisplayName, mfaRequired)
	if err != nil {
		return Role{}, translateWriteError(err)
	}
	if err := s.replacePermissions(ctx, tx, actor, schoolID, roleID, keys); err != nil {
		return Role{}, err
	}
	if err := s.record(ctx, tx, actor, "identity.role_updated", roleID, roleAuditDetails{
		SchoolID: schoolID,
		RoleKey:  roleKeyValue,
		Before:   &roleSnapshot{DisplayName: oldDisplayName, Permissions: oldPermissions},
		After:    &roleSnapshot{DisplayName: role.DisplayName, Permissions: keys},
	}, requestID); err != nil {
		return Role{}, err
	}
	role.ID, role.Key, role.MFARequired, role.Permissions = roleID, roleKeyValue, mfaRequired, keys
	return role, nil
}

func (s Service) RevokeRole(ctx context.Context, tx pgx.Tx, actor, schoolID, roleID, requestID string) error {
	if !identifier.Valid(roleID) {
		return &ValidationError{Field: "roleId"}
	}
	if err := s.authorizeSchool(ctx, tx, actor, schoolID, "school.roles.manage"); err != nil {
		return err
	}
	var roleKeyValue, displayName string
	err := tx.QueryRow(ctx, `SELECT role_key,display_name FROM authz.school_roles
		WHERE school_id=$1 AND id=$2 AND NOT is_system AND revoked_at IS NULL
		FOR UPDATE`, schoolID, roleID).Scan(&roleKeyValue, &displayName)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("lock custom role for revocation: %w", err)
	}
	permissions, err := s.rolePermissionKeys(ctx, tx, schoolID, roleID)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE authz.school_roles
		SET revoked_at=clock_timestamp(),updated_at=clock_timestamp()
		WHERE school_id=$1 AND id=$2`, schoolID, roleID); err != nil {
		return fmt.Errorf("revoke custom role: %w", err)
	}
	return s.record(ctx, tx, actor, "identity.role_revoked", roleID, roleAuditDetails{
		SchoolID: schoolID,
		RoleKey:  roleKeyValue,
		Before:   &roleSnapshot{DisplayName: displayName, Permissions: permissions},
	}, requestID)
}

func (s Service) authorizeSchool(ctx context.Context, tx pgx.Tx, actor, schoolID, permission string) error {
	if !identifier.Valid(schoolID) {
		return &ValidationError{Field: "schoolId"}
	}
	if _, err := (tenancy.Service{}).Get(ctx, tx, actor, schoolID); err != nil {
		return err
	}
	var allowed bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1
		FROM tenancy.membership_role_assignments a
		JOIN tenancy.memberships m
		  ON m.school_id=a.school_id AND m.user_id=a.user_id AND m.status='active'
		JOIN authz.school_roles r
		  ON r.school_id=a.school_id AND r.id=a.role_id AND r.revoked_at IS NULL
		JOIN authz.role_permissions rp
		  ON rp.school_id=r.school_id AND rp.role_id=r.id
		JOIN authz.permission_catalog p
		  ON p.permission_key=rp.permission_key AND p.active
		WHERE a.school_id=$1 AND a.user_id=$2 AND a.revoked_at IS NULL
		  AND rp.permission_key=$3
	)`, schoolID, actor, permission).Scan(&allowed)
	if err != nil {
		return fmt.Errorf("check school permission: %w", err)
	}
	if !allowed {
		return ErrForbidden
	}
	switch permission {
	case "school.roles.manage":
		if _, err := tx.Exec(ctx, `SELECT set_config('app.authz_school_roles_manage','true',true)`); err != nil {
			return fmt.Errorf("set role-management authorization context: %w", err)
		}
	case "school.membership.invite":
		if _, err := tx.Exec(ctx, `SELECT set_config('app.authz_school_membership_invite','true',true)`); err != nil {
			return fmt.Errorf("set invitation authorization context: %w", err)
		}
	}
	return nil
}

func (s Service) RequirePermission(ctx context.Context, tx pgx.Tx, actor, schoolID, permission string) error {
	return s.authorizeSchool(ctx, tx, actor, schoolID, permission)
}

func (s Service) validateDelegable(ctx context.Context, tx pgx.Tx, keys []string) (bool, error) {
	var count int
	var mfaRequired bool
	err := tx.QueryRow(ctx, `SELECT count(*), coalesce(bool_or(requires_mfa),false)
		FROM authz.permission_catalog
		WHERE active AND delegable AND permission_key=ANY($1::text[])`, keys).Scan(&count, &mfaRequired)
	if err != nil {
		return false, fmt.Errorf("validate delegable permissions: %w", err)
	}
	if count != len(keys) {
		return false, &ValidationError{Field: "permissions"}
	}
	return mfaRequired, nil
}

func (s Service) replacePermissions(ctx context.Context, tx pgx.Tx, actor, schoolID, roleID string, keys []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM authz.role_permissions
		WHERE school_id=$1 AND role_id=$2`, schoolID, roleID); err != nil {
		return fmt.Errorf("replace custom role permissions: %w", err)
	}
	for _, key := range keys {
		if _, err := tx.Exec(ctx, `INSERT INTO authz.role_permissions
			(school_id,role_id,permission_key,created_by)
			VALUES ($1,$2,$3,$4)`, schoolID, roleID, key, actor); err != nil {
			return translateWriteError(err)
		}
	}
	return nil
}

func (s Service) rolePermissionKeys(ctx context.Context, tx pgx.Tx, schoolID, roleID string) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT permission_key FROM authz.role_permissions
		WHERE school_id=$1 AND role_id=$2 ORDER BY permission_key`, schoolID, roleID)
	if err != nil {
		return nil, fmt.Errorf("read custom role permissions: %w", err)
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("scan custom role permissions: %w", err)
	}
	return keys, nil
}

func (s Service) record(ctx context.Context, tx pgx.Tx, actor, eventType, subject string, detail roleAuditDetails, requestID string) error {
	details, err := json.Marshal(detail)
	if err != nil {
		return fmt.Errorf("encode role audit: %w", err)
	}
	if len(details) > 1500 {
		return &ValidationError{Field: "permissions"}
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_flow','role_management',true)`); err != nil {
		return fmt.Errorf("set role audit context: %w", err)
	}
	return s.Audit.IdentityEvent(ctx, tx, actor, eventType, subject, requestID, string(details))
}

func normalizeInput(input Input) (Role, []string, error) {
	name := strings.TrimSpace(input.DisplayName)
	if len(name) < 1 || len(name) > 120 {
		return Role{}, nil, &ValidationError{Field: "displayName"}
	}
	if roleKey(name) == "" {
		return Role{}, nil, &ValidationError{Field: "displayName"}
	}
	if len(input.Permissions) == 0 || len(input.Permissions) > 64 {
		return Role{}, nil, &ValidationError{Field: "permissions"}
	}
	keys := append([]string(nil), input.Permissions...)
	sort.Strings(keys)
	for i, key := range keys {
		if len(key) < 3 || len(key) > 128 || (i > 0 && key == keys[i-1]) {
			return Role{}, nil, &ValidationError{Field: "permissions"}
		}
	}
	return Role{DisplayName: name}, keys, nil
}

func roleKey(name string) string {
	var b strings.Builder
	lastUnderscore := false
	for _, r := range strings.ToLower(name) {
		if unicode.IsLetter(r) && r <= unicode.MaxASCII || unicode.IsDigit(r) && r <= unicode.MaxASCII {
			b.WriteRune(r)
			lastUnderscore = false
		} else if b.Len() > 0 && !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	key := strings.Trim(b.String(), "_")
	if len(key) < 2 {
		return ""
	}
	if key[0] < 'a' || key[0] > 'z' {
		key = "role_" + key
	}
	if len(key) > 64 {
		key = strings.TrimRight(key[:64], "_")
	}
	return key
}

func translateWriteError(err error) error {
	var pgerr *pgconn.PgError
	if errors.As(err, &pgerr) && pgerr.Code == "23505" {
		return ErrConflict
	}
	return fmt.Errorf("write school role: %w", err)
}
