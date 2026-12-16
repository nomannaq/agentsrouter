package main

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	dbfs "app/db"
	"app/internal/config"
	"app/internal/store"
)

func migrate(ctx context.Context, cfg config.Config) error {
	pool, err := store.Open(ctx, cfg.DatabaseURL, 2)
	if err != nil {
		return err
	}
	defer pool.Close()

	// The core's tables live in their own Postgres schema, apart from the
	// dashboard's. CORE_DATABASE_URL sets search_path to it.
	if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS core"); err != nil {
		return fmt.Errorf("migrate: create schema: %w", err)
	}

	// 1. River's own tables
	rm, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return fmt.Errorf("migrate: river: %w", err)
	}
	if _, err := rm.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("migrate: river up: %w", err)
	}

	// 2. Our tables
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()

	migrations, err := fs.Sub(dbfs.Migrations, "migrations")
	if err != nil {
		return fmt.Errorf("migrate: embedded files: %w", err)
	}
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("migrate: locker: %w", err)
	}
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations, goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("migrate: goose: %w", err)
	}
	results, err := p.Up(ctx)
	if err != nil {
		return fmt.Errorf("migrate: goose up: %w", err)
	}
	for _, r := range results {
		slog.Info("migrated", "version", r.Source.Version, "file", r.Source.Path)
	}
	return nil
}
