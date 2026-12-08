package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

func run(ctx context.Context, migrationsDir string) error {

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open database for migrations: %w", err)
	}
	defer db.Close()

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("configure migration lock: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db,
		os.DirFS(migrationsDir), goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}
	migrations, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	slog.Info("database migrations complete", "applied", len(migrations))
	if catalogPath := os.Getenv("JUDGE_CATALOG_SEED"); catalogPath != "" {
		catalog, err := os.ReadFile(catalogPath)
		if err != nil {
			return fmt.Errorf("read task catalog: %w", err)
		}
		if _, err := db.ExecContext(ctx, string(catalog)); err != nil {
			return fmt.Errorf("import task catalog: %w", err)
		}
		slog.Info("task catalog import complete")
	}
	return nil
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, "/migrations"); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}
}
