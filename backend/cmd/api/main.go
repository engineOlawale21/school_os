package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"schoolos.local/backend/api"
	"schoolos.local/backend/internal/app"
	"schoolos.local/backend/internal/platform/db"
	"schoolos.local/backend/internal/platform/securepayload"
)

func main() {
	if err := run(); err != nil {
		slog.Error("API stopped", "reason", err.Error())
		os.Exit(1)
	}
}
func run() error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if os.Getenv("DATABASE_URL") == "" {
		return errors.New("DATABASE_URL is required")
	}
	encryptionKey, err := securepayload.ParseKey(os.Getenv("IDENTITY_ENCRYPTION_KEY"))
	if err != nil {
		return errors.New("IDENTITY_ENCRYPTION_KEY must be configured as base64-encoded 32-byte key material")
	}
	authTestingValue := os.Getenv("SCHOOL_OS_ENABLE_AUTH_TESTING")
	if authTestingValue != "" && authTestingValue != "true" && authTestingValue != "false" {
		return errors.New("SCHOOL_OS_ENABLE_AUTH_TESTING must be either true or false")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	pool, err := db.Open(startup, os.Getenv("DATABASE_URL"))
	if err != nil {
		return errors.New("database initialization failed; verify role, connection and schema")
	}
	defer pool.Close()
	handler, err := app.NewHandlerWithOptions(
		app.NewServiceWithIdentityEncryptionKey(pool, encryptionKey),
		os.Getenv("APP_ORIGIN"),
		logger,
		app.HandlerOptions{
			Environment:       os.Getenv("APP_ENV"),
			EnableAuthTesting: authTestingValue == "true",
		},
	)
	if err != nil {
		return err
	}
	handler = api.WithSwaggerUI(handler)
	address := os.Getenv("APP_BIND_ADDRESS")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	server := &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	logger.Info("API listening", "address", address)
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return errors.New("HTTP listener failed")
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return errors.New("HTTP shutdown deadline exceeded")
		}
		return nil
	}
}
