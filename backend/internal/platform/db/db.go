package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("invalid database configuration")
	}
	cfg.MaxConns = 10
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "5000"
	cfg.ConnConfig.RuntimeParams["lock_timeout"] = "3000"
	cfg.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = "10000"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}
	if err := Ready(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func Ready(ctx context.Context, pool *pgxpool.Pool) error {
	var safe bool
	err := pool.QueryRow(ctx, `SELECT NOT (rolsuper OR rolbypassrls OR rolcreaterole OR rolcreatedb)
        AND NOT EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
            WHERE n.nspname IN ('identity','tenancy','audit','platform') AND pg_has_role(current_user,c.relowner,'MEMBER'))
        FROM pg_roles WHERE rolname=current_user`).Scan(&safe)
	if err != nil {
		return fmt.Errorf("check database role: %w", err)
	}
	if !safe {
		return fmt.Errorf("unsafe runtime database role")
	}
	var version int
	if err := pool.QueryRow(ctx, `SELECT version FROM platform.schema_version`).Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if version != 10 && version != 11 && version != 12 {
		return fmt.Errorf("incompatible schema version")
	}
	return nil
}

// Rollback uses a bounded independent context so canceled requests still release
// their transaction. Calling it after Commit is harmless.
func Rollback(tx pgx.Tx) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = tx.Rollback(ctx)
}
