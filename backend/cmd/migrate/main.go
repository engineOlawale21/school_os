package main

import (
	"context"
	"log/slog"
	"os"
	"schoolos.local/backend/internal/platform/migrate"
	"time"
)

func main() {
	direction := "up"
	if len(os.Args) > 1 {
		direction = os.Args[1]
	}
	url := os.Getenv("MIGRATION_DATABASE_URL")
	if url == "" {
		slog.Error("MIGRATION_DATABASE_URL is required")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := migrate.Run(ctx, url, direction); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}
	slog.Info("migration complete", "direction", direction)
}
