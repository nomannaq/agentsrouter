package feature_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestTheAppConnectsAsAnOrdinaryRole(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user, err := db.SelectOne[string](ctx, "select current_user")
	if err != nil {
		t.Fatal(err)
	}
	if user != "app" {
		t.Fatalf("current_user = %q, want app", user)
	}

	type role struct {
		Super     bool `db:"rolsuper"`
		BypassRLS bool `db:"rolbypassrls"`
	}
	flags, err := db.SelectOne[role](ctx, "select rolsuper, rolbypassrls from pg_roles where rolname = current_user")
	if err != nil {
		t.Fatal(err)
	}
	if flags.Super || flags.BypassRLS {
		t.Fatalf("rolsuper = %t, rolbypassrls = %t, want false, false", flags.Super, flags.BypassRLS)
	}

	refused := func(statement string) {
		t.Helper()
		err := db.Transaction(ctx, func(ctx context.Context) error {
			_, err := db.Exec(ctx, statement)
			return err
		})
		var queryErr *db.QueryError
		if !errors.As(err, &queryErr) || queryErr.Code != "42501" {
			t.Fatalf("%s: %v, want SQLSTATE 42501", statement, err)
		}
	}
	refused("create table probe (id int)")
	refused("update migrations set batch = batch")
	refused("delete from migrations")
	refused("select nextval('migrations_id_seq')")

	if _, err := db.SelectOne[int64](ctx, "select count(*) from users"); err != nil {
		t.Fatal(err)
	}
}
