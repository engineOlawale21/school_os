package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"schoolos.local/backend/internal/modules/identity"
	"schoolos.local/backend/internal/platform/db"
	"schoolos.local/backend/internal/platform/identifier"
	"schoolos.local/backend/internal/platform/securepayload"
)

const (
	batchSize       = 10
	maxAttempts     = 10
	leaseDuration   = 3 * time.Minute
	deliveryTimeout = 10 * time.Second
)

type delivery struct {
	id             string
	recipient      string
	template       string
	ciphertext     []byte
	idempotencyKey string
	attempts       int
}

func main() {
	if err := run(); err != nil {
		slog.Error("email worker stopped", "reason", err.Error())
		os.Exit(1)
	}
}

func run() error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	databaseURL := os.Getenv("EMAIL_WORKER_DATABASE_URL")
	if databaseURL == "" {
		return errors.New("EMAIL_WORKER_DATABASE_URL is required")
	}
	key, err := securepayload.ParseKey(os.Getenv("IDENTITY_ENCRYPTION_KEY"))
	if err != nil {
		return errors.New("IDENTITY_ENCRYPTION_KEY must be configured as base64-encoded 32-byte key material")
	}
	smtpAddress, err := parseSMTPAddress(os.Getenv("SMTP_ADDR"))
	if err != nil {
		return err
	}
	origin := os.Getenv("APP_ORIGIN")
	if origin == "" {
		return errors.New("APP_ORIGIN is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	pool, err := db.Open(startup, databaseURL)
	if err != nil {
		return errors.New("database initialization failed; verify worker role, connection and schema")
	}
	defer pool.Close()

	owner := identifier.New()
	logger.Info("email worker started")
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := processAvailable(ctx, pool, key, smtpAddress, origin, owner); err != nil {
			logger.Error("email outbox batch failed")
		}
		select {
		case <-ctx.Done():
			logger.Info("email worker stopped")
			return nil
		case <-ticker.C:
		}
	}
}

func processAvailable(ctx context.Context, pool *pgxpool.Pool, key []byte, smtpAddress, origin, owner string) error {
	items, err := claim(ctx, pool, owner)
	if err != nil {
		return err
	}
	for _, item := range items {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err := deliver(ctx, item, key, smtpAddress, origin)
		if err != nil {
			if updateErr := markFailure(ctx, pool, item, owner); updateErr != nil {
				return updateErr
			}
			continue
		}
		if err := markSent(ctx, pool, item.id, owner); err != nil {
			return err
		}
	}
	return nil
}

func claim(ctx context.Context, pool *pgxpool.Pool, owner string) ([]delivery, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin outbox claim: %w", err)
	}
	defer db.Rollback(tx)
	if _, err := tx.Exec(ctx, `SELECT set_config('app.worker_id',$1,true)`, owner); err != nil {
		return nil, fmt.Errorf("set outbox worker context: %w", err)
	}
	_, err = tx.Exec(ctx, `UPDATE identity.email_outbox
		SET status='failed', lease_owner=NULL, lease_expires_at=NULL,
		    last_error='delivery attempts exhausted', updated_at=clock_timestamp()
		WHERE status='leased' AND lease_expires_at <= clock_timestamp() AND attempts >= $1`, maxAttempts)
	if err != nil {
		return nil, fmt.Errorf("expire exhausted outbox leases: %w", err)
	}
	rows, err := tx.Query(ctx, `WITH candidates AS (
		SELECT id FROM identity.email_outbox
		WHERE attempts < $1 AND available_at <= clock_timestamp()
		  AND (status='queued' OR (status='leased' AND lease_expires_at <= clock_timestamp()))
		ORDER BY created_at, id
		FOR UPDATE SKIP LOCKED
		LIMIT $2
	)
	UPDATE identity.email_outbox AS outbox
	SET status='leased', attempts=outbox.attempts+1, lease_owner=$3,
	    lease_expires_at=clock_timestamp()+($4::double precision * interval '1 millisecond'), updated_at=clock_timestamp()
	FROM candidates
	WHERE outbox.id=candidates.id
	RETURNING outbox.id::text, outbox.recipient, outbox.template,
	          outbox.payload_ciphertext, outbox.idempotency_key, outbox.attempts`,
		maxAttempts, batchSize, owner, leaseDuration.Milliseconds())
	if err != nil {
		return nil, fmt.Errorf("lease outbox messages: %w", err)
	}
	items := make([]delivery, 0, batchSize)
	for rows.Next() {
		var item delivery
		if err := rows.Scan(&item.id, &item.recipient, &item.template, &item.ciphertext, &item.idempotencyKey, &item.attempts); err != nil {
			rows.Close()
			return nil, fmt.Errorf("read leased outbox message: %w", err)
		}
		items = append(items, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate leased outbox messages: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit outbox lease: %w", err)
	}
	return items, nil
}

func deliver(ctx context.Context, item delivery, key []byte, smtpAddress, origin string) error {
	var message []byte
	var err error
	switch item.template {
	case "identity.email_verification":
		message, err = identity.BuildVerificationEmail(key, item.ciphertext, item.idempotencyKey, item.recipient, origin)
	case "identity.membership_invitation":
		message, err = identity.BuildInvitationEmail(key, item.ciphertext, item.idempotencyKey, item.recipient, origin)
	default:
		return errors.New("unsupported email template")
	}
	if err != nil {
		return err
	}
	address, err := mail.ParseAddress(item.recipient)
	if err != nil || address.Address != item.recipient {
		return errors.New("invalid email recipient")
	}
	ctx, cancel := context.WithTimeout(ctx, deliveryTimeout)
	defer cancel()
	connection, err := (&net.Dialer{}).DialContext(ctx, "tcp", smtpAddress)
	if err != nil {
		return err
	}
	defer connection.Close()
	deadline, ok := ctx.Deadline()
	if !ok {
		return errors.New("SMTP delivery has no deadline")
	}
	if err := connection.SetDeadline(deadline); err != nil {
		return err
	}
	host, _, err := net.SplitHostPort(smtpAddress)
	if err != nil {
		return err
	}
	client, err := smtp.NewClient(connection, host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Mail("no-reply@schoolos.local"); err != nil {
		return err
	}
	if err := client.Rcpt(address.Address); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := io.Copy(writer, bytes.NewReader(message)); err != nil {
		_ = writer.Close()
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	_ = client.Quit()
	return nil
}

func markSent(ctx context.Context, pool *pgxpool.Pool, id, owner string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin sent acknowledgement: %w", err)
	}
	defer db.Rollback(tx)
	if _, err := tx.Exec(ctx, `SELECT set_config('app.worker_id',$1,true)`, owner); err != nil {
		return fmt.Errorf("set outbox worker context: %w", err)
	}
	tag, err := tx.Exec(ctx, `UPDATE identity.email_outbox
		SET status='sent', sent_at=clock_timestamp(), lease_owner=NULL, lease_expires_at=NULL,
		    last_error=NULL, updated_at=clock_timestamp()
		WHERE id=$1 AND status='leased' AND lease_owner=$2`, id, owner)
	if err != nil {
		return fmt.Errorf("mark outbox message sent: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return errors.New("outbox lease lost before acknowledgement")
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit sent acknowledgement: %w", err)
	}
	return nil
}

func markFailure(ctx context.Context, pool *pgxpool.Pool, item delivery, owner string) error {
	delay := time.Duration(1<<min(item.attempts, 8)) * time.Minute
	if delay > 6*time.Hour {
		delay = 6 * time.Hour
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin outbox retry update: %w", err)
	}
	defer db.Rollback(tx)
	if _, err := tx.Exec(ctx, `SELECT set_config('app.worker_id',$1,true)`, owner); err != nil {
		return fmt.Errorf("set outbox worker context: %w", err)
	}
	tag, err := tx.Exec(ctx, `UPDATE identity.email_outbox
		SET status=CASE WHEN attempts >= $3 THEN 'failed' ELSE 'queued' END,
		    available_at=clock_timestamp()+($4::double precision * interval '1 millisecond'),
		    lease_owner=NULL, lease_expires_at=NULL,
		    last_error=CASE WHEN attempts >= $3 THEN 'delivery attempts exhausted' ELSE 'delivery failed' END,
		    updated_at=clock_timestamp()
		WHERE id=$1 AND status='leased' AND lease_owner=$2`, item.id, owner, maxAttempts, delay.Milliseconds())
	if err != nil {
		return fmt.Errorf("schedule outbox retry: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return errors.New("outbox lease lost before failure update")
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit outbox retry update: %w", err)
	}
	return nil
}

func parseSMTPAddress(address string) (string, error) {
	host, portText, err := net.SplitHostPort(address)
	if err != nil {
		return "", errors.New("SMTP_ADDR must be a loopback IP and port, for example 127.0.0.1:1025")
	}
	ip := net.ParseIP(host)
	port, portErr := strconv.Atoi(portText)
	if ip == nil || !ip.IsLoopback() || portErr != nil || port < 1 || port > 65535 {
		return "", errors.New("SMTP_ADDR must target a loopback IP and valid port; remote mail delivery is disabled")
	}
	return net.JoinHostPort(ip.String(), strconv.Itoa(port)), nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
