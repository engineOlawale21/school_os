package tenancy

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"schoolos.local/backend/internal/platform/identifier"
)

var ErrNotFound = errors.New("school not found")
var ErrValidation = errors.New("invalid school query")
var ErrMembershipExists = errors.New("school membership already exists")

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid " + e.Field }
func (e *ValidationError) Unwrap() error { return ErrValidation }

type School struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Timezone    string `json:"timezone"`
}
type Page struct {
	Items      []School `json:"items"`
	NextCursor *string  `json:"nextCursor"`
}
type Query struct {
	Limit int
	After string
}
type Service struct{}

func ParseQuery(limit, cursor string) (Query, error) {
	q := Query{Limit: 20, After: "00000000-0000-0000-0000-000000000000"}
	if limit != "" {
		n, err := strconv.Atoi(limit)
		if err != nil || n < 1 || n > 100 {
			return q, &ValidationError{Field: "limit"}
		}
		q.Limit = n
	}
	if cursor != "" {
		if len(cursor) != 48 {
			return q, &ValidationError{Field: "cursor"}
		}
		b, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
		if err != nil || !identifier.Valid(string(b)) {
			return q, &ValidationError{Field: "cursor"}
		}
		q.After = string(b)
	}
	return q, nil
}

func (Service) Get(ctx context.Context, tx pgx.Tx, actor, id string) (School, error) {
	var school School
	if !identifier.Valid(id) {
		return school, &ValidationError{Field: "schoolId"}
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.school_id',$1,true)`, id); err != nil {
		return school, fmt.Errorf("set school context: %w", err)
	}
	err := tx.QueryRow(ctx, `SELECT id::text,display_name,timezone FROM tenancy.schools WHERE id=$1 AND status='active' FOR SHARE`, id).Scan(&school.ID, &school.DisplayName, &school.Timezone)
	if errors.Is(err, pgx.ErrNoRows) {
		return school, ErrNotFound
	}
	if err != nil {
		return school, fmt.Errorf("read school: %w", err)
	}
	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM tenancy.memberships WHERE school_id=$1 AND user_id=$2 FOR SHARE`, id, actor).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return School{}, ErrNotFound
	}
	if err != nil {
		return School{}, fmt.Errorf("authorize school: %w", err)
	}
	if status != "active" {
		return School{}, ErrNotFound
	}
	return school, nil
}

func (s Service) List(ctx context.Context, tx pgx.Tx, actor string, q Query) (Page, error) {
	page := Page{Items: make([]School, 0)}
	// Candidate discovery is RLS restricted; Get locks and rechecks each result.
	rows, err := tx.Query(ctx, `SELECT s.id::text FROM tenancy.schools s JOIN tenancy.memberships m ON m.school_id=s.id
        WHERE m.user_id=$1 AND m.status='active' AND s.status='active' AND s.id>$2::uuid ORDER BY s.id LIMIT $3`, actor, q.After, q.Limit+1)
	if err != nil {
		return page, fmt.Errorf("list schools: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return page, fmt.Errorf("scan schools: %w", err)
	}
	for _, id := range ids {
		school, err := s.Get(ctx, tx, actor, id)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return page, err
		}
		page.Items = append(page.Items, school)
	}
	if len(page.Items) > q.Limit {
		page.Items = page.Items[:q.Limit]
		c := base64.RawURLEncoding.EncodeToString([]byte(page.Items[len(page.Items)-1].ID))
		page.NextCursor = &c
	}
	return page, nil
}

// AcceptInvitation creates the school membership and its normalized role grant.
// The identity module has already consumed the matching invitation in this
// transaction; RLS verifies that relationship for both writes.
func (Service) AcceptInvitation(ctx context.Context, tx pgx.Tx, userID, schoolID, roleID, roleKey, inviterID string) error {
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
		return fmt.Errorf("set invitee context: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.school_id',$1,true)`, schoolID); err != nil {
		return fmt.Errorf("set invitation school context: %w", err)
	}
	var active bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tenancy.schools WHERE id=$1 AND status='active')`, schoolID).Scan(&active); err != nil {
		return fmt.Errorf("check invited school: %w", err)
	}
	if !active {
		return ErrNotFound
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tenancy.memberships WHERE school_id=$1 AND user_id=$2)`, schoolID, userID).Scan(&exists); err != nil {
		return fmt.Errorf("check existing membership: %w", err)
	}
	if exists {
		return ErrMembershipExists
	}
	legacyRole := roleKey
	switch roleKey {
	case "school_admin", "academic_officer", "teacher", "finance_officer", "gate_officer", "student", "guardian", "safeguarding_moderator":
	default:
		legacyRole = "custom"
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenancy.memberships(school_id,user_id,role,status)
		VALUES ($1,$2,$3,'active')`, schoolID, userID, legacyRole); err != nil {
		return fmt.Errorf("create invited membership: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenancy.membership_role_assignments(id,school_id,user_id,role_id,assigned_by)
		VALUES (gen_random_uuid(),$1,$2,$3,$4)`, schoolID, userID, roleID, inviterID); err != nil {
		return fmt.Errorf("assign invited school role: %w", err)
	}
	return nil
}
