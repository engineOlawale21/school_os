package identity

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"schoolos.local/backend/internal/modules/authorization"
	"schoolos.local/backend/internal/modules/tenancy"
	"schoolos.local/backend/internal/platform/identifier"
	"schoolos.local/backend/internal/platform/securepayload"
)

var ErrInvitationNotFound = errors.New("invitation not found")

type Invitation struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	RoleID    string    `json:"roleId"`
	RoleKey   string    `json:"roleKey"`
	RoleName  string    `json:"roleName"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type InvitationInput struct {
	Email  string `json:"email"`
	RoleID string `json:"roleId"`
}

type InvitationQuery struct {
	Limit     int
	AfterTime time.Time
	AfterID   string
	HasCursor bool
}

type InvitationPage struct {
	Items      []Invitation `json:"items"`
	NextCursor *string      `json:"nextCursor"`
}

// InvitationAcceptance carries only server-read invitation claims into the
// application coordinator and tenancy module.
type InvitationAcceptance struct {
	InvitationID string
	UserID       string
	SchoolID     string
	RoleID       string
	InviterID    string
}

type invitationEmailPayload struct {
	Token  string `json:"token"`
	School string `json:"school"`
	Role   string `json:"role"`
}

func ParseInvitationQuery(limit, cursor string) (InvitationQuery, error) {
	query := InvitationQuery{Limit: 20}
	if limit != "" {
		var err error
		query.Limit, err = strconv.Atoi(limit)
		if err != nil || query.Limit < 1 || query.Limit > 100 {
			return query, &authorization.ValidationError{Field: "limit"}
		}
	}
	if cursor == "" {
		return query, nil
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil {
		return query, &authorization.ValidationError{Field: "cursor"}
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 2 || !identifier.Valid(parts[1]) {
		return query, &authorization.ValidationError{Field: "cursor"}
	}
	query.AfterTime, err = time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return query, &authorization.ValidationError{Field: "cursor"}
	}
	query.AfterID = parts[1]
	query.HasCursor = true
	return query, nil
}

func (s Service) CreateInvitation(ctx context.Context, tx pgx.Tx, actor, schoolID string, input InvitationInput, requestID string) (Invitation, error) {
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return Invitation{}, err
	}
	if !identifier.Valid(input.RoleID) {
		return Invitation{}, &authorization.ValidationError{Field: "roleId"}
	}
	if err := (authorization.Service{}).RequirePermission(ctx, tx, actor, schoolID, "school.membership.invite"); err != nil {
		return Invitation{}, err
	}
	school, err := (tenancy.Service{}).Get(ctx, tx, actor, schoolID)
	if err != nil {
		return Invitation{}, err
	}
	var roleKey, roleName string
	err = tx.QueryRow(ctx, `SELECT role_key,display_name FROM authz.school_roles
		WHERE school_id=$1 AND id=$2 AND revoked_at IS NULL`, schoolID, input.RoleID).
		Scan(&roleKey, &roleName)
	if errors.Is(err, pgx.ErrNoRows) {
		return Invitation{}, ErrInvitationNotFound
	}
	if err != nil {
		return Invitation{}, fmt.Errorf("read invitation role: %w", err)
	}

	token, tokenHash, err := generateToken(VerificationTokenBytes)
	if err != nil {
		return Invitation{}, fmt.Errorf("generate invitation token: %w", err)
	}
	invitationID := identifier.New()
	deliveryKey := "invitation:" + invitationID
	payload, err := json.Marshal(invitationEmailPayload{Token: token, School: school.DisplayName, Role: roleName})
	if err != nil {
		return Invitation{}, fmt.Errorf("encode invitation email: %w", err)
	}
	ciphertext, err := securepayload.Encrypt(s.EncryptionKey, payload, []byte(deliveryKey))
	if err != nil {
		return Invitation{}, fmt.Errorf("encrypt invitation email: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_flow','invitation_management',true)`); err != nil {
		return Invitation{}, fmt.Errorf("set invitation flow: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_email',$1,true)`, email); err != nil {
		return Invitation{}, fmt.Errorf("set invitation email context: %w", err)
	}
	var created, expires time.Time
	err = tx.QueryRow(ctx, `WITH stamp AS (SELECT clock_timestamp() AS created_at)
		INSERT INTO identity.invitations
			(id,school_id,role_id,invited_email,token_hash,inviter_user_id,delivery_key,created_at,expires_at)
		SELECT $1,$2,$3,$4,$5,$6,$7,stamp.created_at,stamp.created_at+interval '72 hours'
		FROM stamp
		RETURNING created_at,expires_at`,
		invitationID, schoolID, input.RoleID, email, tokenHash, actor, deliveryKey).
		Scan(&created, &expires)
	if err != nil {
		return Invitation{}, fmt.Errorf("create school invitation: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO identity.email_outbox
		(id,user_id,recipient,template,payload_ciphertext,idempotency_key)
		VALUES (gen_random_uuid(),$1,$2,'identity.membership_invitation',$3,$4)`,
		actor, email, ciphertext, deliveryKey); err != nil {
		return Invitation{}, fmt.Errorf("enqueue invitation email: %w", err)
	}
	details, err := json.Marshal(map[string]string{"schoolId": schoolID, "roleId": input.RoleID})
	if err != nil {
		return Invitation{}, fmt.Errorf("encode invitation audit: %w", err)
	}
	if err := s.Audit.IdentityEvent(ctx, tx, actor, "identity.invitation_created", invitationID, requestID, string(details)); err != nil {
		return Invitation{}, fmt.Errorf("audit invitation: %w", err)
	}
	return Invitation{
		ID: invitationID, Email: email, RoleID: input.RoleID, RoleKey: roleKey,
		RoleName: roleName, Status: "pending", CreatedAt: created, ExpiresAt: expires,
	}, nil
}

func (s Service) ListInvitations(ctx context.Context, tx pgx.Tx, actor, schoolID string, query InvitationQuery) (InvitationPage, error) {
	page := InvitationPage{Items: make([]Invitation, 0)}
	if err := (authorization.Service{}).RequirePermission(ctx, tx, actor, schoolID, "school.membership.invite"); err != nil {
		return page, err
	}
	const statement = `
		SELECT i.id::text, i.invited_email AS email, r.id::text AS role_id,
			r.role_key AS role_key, r.display_name AS role_name,
			CASE
				WHEN i.accepted_at IS NOT NULL THEN 'accepted'
				WHEN i.revoked_at IS NOT NULL THEN 'revoked'
				WHEN i.expires_at <= clock_timestamp() THEN 'expired'
				ELSE 'pending'
			END AS status,
			i.created_at, i.expires_at
		FROM identity.invitations i
		JOIN authz.school_roles r
		  ON r.school_id=i.school_id AND r.id=i.role_id
		WHERE i.school_id=$1
		  AND (NOT $2::boolean OR (i.created_at,i.id)<($3::timestamptz,$4::uuid))
		ORDER BY i.created_at DESC,i.id DESC
		LIMIT $5`
	var rows pgx.Rows
	var err error
	if query.HasCursor {
		rows, err = tx.Query(ctx, statement, schoolID, true, query.AfterTime, query.AfterID, query.Limit+1)
	} else {
		rows, err = tx.Query(ctx, statement, schoolID, false, nil, nil, query.Limit+1)
	}
	if err != nil {
		return page, fmt.Errorf("list school invitations: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[Invitation])
	if err != nil {
		return page, fmt.Errorf("scan school invitations: %w", err)
	}
	if len(items) > query.Limit {
		items = items[:query.Limit]
		last := items[len(items)-1]
		cursor := base64.RawURLEncoding.EncodeToString([]byte(last.CreatedAt.Format(time.RFC3339Nano) + "|" + last.ID))
		page.NextCursor = &cursor
	}
	page.Items = items
	return page, nil
}

func (s Service) RevokeInvitation(ctx context.Context, tx pgx.Tx, actor, schoolID, invitationID, requestID string) error {
	if !identifier.Valid(invitationID) {
		return &authorization.ValidationError{Field: "invitationId"}
	}
	if err := (authorization.Service{}).RequirePermission(ctx, tx, actor, schoolID, "school.membership.invite"); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_flow','invitation_management',true)`); err != nil {
		return fmt.Errorf("set invitation flow: %w", err)
	}
	tag, err := tx.Exec(ctx, `UPDATE identity.invitations
		SET revoked_at=clock_timestamp(),revoked_by=$3
		WHERE school_id=$1 AND id=$2 AND accepted_at IS NULL AND revoked_at IS NULL
		  AND expires_at > clock_timestamp()`, schoolID, invitationID, actor)
	if err != nil {
		return fmt.Errorf("revoke school invitation: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrInvitationNotFound
	}
	details, err := json.Marshal(map[string]string{"schoolId": schoolID})
	if err != nil {
		return fmt.Errorf("encode invitation revocation audit: %w", err)
	}
	if err := s.Audit.IdentityEvent(ctx, tx, actor, "identity.invitation_revoked", invitationID, requestID, string(details)); err != nil {
		return fmt.Errorf("audit invitation revocation: %w", err)
	}
	return nil
}

// AcceptInvitation authenticates the invitee, provisions or activates the
// global identity, and consumes the invitation in the caller's transaction.
// Membership and role writes are delegated to Tenancy by the app coordinator.
func (s Service) AcceptInvitation(ctx context.Context, tx pgx.Tx, token, password, requestID string) (InvitationAcceptance, error) {
	var result InvitationAcceptance
	if err := validatePassword(password); err != nil {
		return result, err
	}
	hash, err := encodedTokenHash(token, VerificationTokenBytes)
	if err != nil {
		return result, ErrInvitationNotFound
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_flow','invitation_acceptance',true)`); err != nil {
		return result, fmt.Errorf("set invitation acceptance flow: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.invitation_token_hash',$1,true)`, hex.EncodeToString(hash)); err != nil {
		return result, fmt.Errorf("set invitation token context: %w", err)
	}
	var invitationID, schoolID, roleID, email, inviterID string
	err = tx.QueryRow(ctx, `SELECT id::text,school_id::text,role_id::text,invited_email,inviter_user_id::text
		FROM identity.invitations
		WHERE token_hash=$1 AND accepted_at IS NULL AND revoked_at IS NULL
		  AND expires_at > clock_timestamp()
		FOR UPDATE`, hash).Scan(&invitationID, &schoolID, &roleID, &email, &inviterID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return result, ErrInvitationNotFound
		}
		return result, fmt.Errorf("load invitation for acceptance: %w", err)
	}
	if err := s.CheckRateLimit(ctx, tx, invitationID, "invitation", 5, 15*time.Minute); err != nil {
		return result, err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_email',$1,true)`, email); err != nil {
		return result, fmt.Errorf("set invitation email context: %w", err)
	}

	var userID, status string
	var emailVerifiedAt *time.Time
	err = tx.QueryRow(ctx, `SELECT id::text,status,email_verified_at FROM identity.users WHERE email=$1`, email).
		Scan(&userID, &status, &emailVerifiedAt)
	newUser := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !newUser {
		return result, fmt.Errorf("find invited identity: %w", err)
	}
	if newUser {
		passwordHash, hashErr := hashPassword(password)
		if hashErr != nil {
			return result, fmt.Errorf("hash invitation password: %w", hashErr)
		}
		userID = identifier.New()
		if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
			return result, fmt.Errorf("set new invitee context: %w", err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO identity.users(id,status,email,email_verified_at)
			VALUES ($1,'active',$2,clock_timestamp())`, userID, email); err != nil {
			return result, fmt.Errorf("create invited identity: %w", err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO identity.password_credentials(user_id,password_hash)
			VALUES ($1,$2)`, userID, passwordHash); err != nil {
			return result, fmt.Errorf("create invited credential: %w", err)
		}
	} else {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
			return result, fmt.Errorf("set existing invitee context: %w", err)
		}
		if status != "active" && status != "pending" {
			_ = verifyPassword(password, dummyPasswordHash)
			return result, ErrInvalidCredentials
		}
		var passwordHash string
		err := tx.QueryRow(ctx, `SELECT password_hash FROM identity.password_credentials WHERE user_id=$1`, userID).Scan(&passwordHash)
		if err != nil || !verifyPassword(password, passwordHash) {
			return result, ErrInvalidCredentials
		}
		if status == "pending" {
			tag, err := tx.Exec(ctx, `UPDATE identity.users SET status='active',email_verified_at=clock_timestamp()
				WHERE id=$1 AND status='pending'`, userID)
			if err != nil {
				return result, fmt.Errorf("activate invited identity: %w", err)
			}
			if tag.RowsAffected() != 1 {
				return result, ErrInvalidCredentials
			}
		} else if emailVerifiedAt == nil {
			return result, ErrInvalidCredentials
		}
	}

	tag, err := tx.Exec(ctx, `UPDATE identity.invitations
		SET accepted_at=clock_timestamp(),accepted_by_user_id=$2
		WHERE id=$1 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > clock_timestamp()`, invitationID, userID)
	if err != nil {
		return result, fmt.Errorf("consume invitation: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return result, ErrInvitationNotFound
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.school_id',$1,true)`, schoolID); err != nil {
		return result, fmt.Errorf("set invited school context: %w", err)
	}
	details, err := json.Marshal(map[string]string{"schoolId": schoolID, "roleId": roleID, "newAccount": fmt.Sprint(newUser)})
	if err != nil {
		return result, fmt.Errorf("encode invitation acceptance audit: %w", err)
	}
	if err := s.Audit.IdentityEvent(ctx, tx, userID, "identity.invitation_accepted", invitationID, requestID, string(details)); err != nil {
		return result, fmt.Errorf("audit invitation acceptance: %w", err)
	}
	return InvitationAcceptance{
		InvitationID: invitationID, UserID: userID, SchoolID: schoolID,
		RoleID: roleID, InviterID: inviterID,
	}, nil
}
