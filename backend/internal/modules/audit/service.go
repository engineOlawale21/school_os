package audit

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"schoolos.local/backend/internal/platform/identifier"
)

type Service struct{}

func (Service) SessionRevoked(ctx context.Context, tx pgx.Tx, actor, session, requestID string) error {
	_, err := tx.Exec(ctx, `INSERT INTO audit.events(id, actor_user_id, event_type, subject_id, request_id)
        VALUES ($1,$2,'identity.session_revoked',$3,$4)`, identifier.New(), actor, session, requestID)
	if err != nil {
		return fmt.Errorf("append session revocation audit: %w", err)
	}
	return nil
}

func (Service) IdentityEvent(ctx context.Context, tx pgx.Tx, actor, eventType, subject, requestID, details string) error {
	_, err := tx.Exec(ctx, `INSERT INTO audit.identity_events(id, actor_user_id, event_type, subject_id, request_id, details)
        VALUES ($1,$2,$3,$4,$5,$6)`, identifier.New(), actor, eventType, subject, requestID, details)
	if err != nil {
		return fmt.Errorf("append identity event audit: %w", err)
	}
	return nil
}
