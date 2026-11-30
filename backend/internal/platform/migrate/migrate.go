package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"schoolos.local/backend/migrations"
)

func Run(ctx context.Context, url, direction string) error {
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		return fmt.Errorf("invalid migration database configuration")
	}
	if direction != "up" && direction != "down" {
		return fmt.Errorf("direction must be up or down")
	}
	if direction == "down" && !strings.HasSuffix(cfg.Database, "_test") {
		return fmt.Errorf("down migrations require a disposable _test database")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		return fmt.Errorf("open migration database: %w", err)
	}
	defer db.Close()
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("create migration lock: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.Files, goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}
	if direction == "down" {
		_, err = provider.Down(ctx)
	} else {
		_, err = provider.Up(ctx)
	}
	if err != nil {
		return fmt.Errorf("migrate %s: %w", direction, err)
	}
	return nil
}
