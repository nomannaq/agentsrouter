package main

import (
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/peterldowns/pgtestdb"

	"app/internal/config"
)

// Runs the real migrations on an empty database, twice, then checks that the
// database itself refuses to take an org below its floor.
func TestMigrate(t *testing.T) {
	raw := os.Getenv("TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("TEST_DATABASE_URL not set; run `make up` and `make test`")
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	pass, _ := u.User.Password()
	dbConf := pgtestdb.Custom(t, pgtestdb.Config{
		DriverName: "pgx",
		Host:       u.Hostname(),
		Port:       u.Port(),
		User:       u.User.Username(),
		Password:   pass,
		Database:   strings.TrimPrefix(u.Path, "/"),
		Options:    u.RawQuery,
	}, pgtestdb.NoopMigrator{})

	ctx := t.Context()
	cfg := config.Config{DatabaseURL: dbConf.URL()}
	for range 2 {
		if err := migrate(ctx, cfg); err != nil {
			t.Fatal(err)
		}
	}

	conn, err := pgx.Connect(ctx, dbConf.URL())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)

	_, err = conn.Exec(ctx, "INSERT INTO orgs (name, balance_micro, reserved_micro) VALUES ('x', 10, 11)")
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "within_floor" {
		t.Fatalf("want within_floor violation, got %v", err)
	}
}
