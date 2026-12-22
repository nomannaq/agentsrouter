package tests

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"app/database/factories"
)

// Committed returns a context whose queries commit and run on several
// connections at once, for concurrency tests. New can't do that: it keeps each
// test in one transaction. Queries log in as app, as in production.
//
// It empties orgs and users, and every table that refers to them, when the
// test ends. Only this test binary uses the database, so don't mix it with
// t.Parallel.
func Committed(t testing.TB) context.Context {
	t.Helper()

	ctx := New(t).Context()
	owner, err := url.Parse(config.From(ctx).Database.URL)
	if err != nil {
		t.Fatal("the test database URL is not a URL")
	}
	// The cleanup empties tables, so never point it at another database.
	if !strings.Contains(owner.Path, "_test") {
		t.Fatalf("refusing to commit to %s: it is not a test database", owner.Path)
	}
	app := *owner
	app.User = url.UserPassword("app", "app")

	pool, err := db.Open(db.Config{URL: app.String(), MaxConnections: 40}, postgres.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = pool.Close()
		emptyTestDatabase(t, owner.String())
	})

	return pool.Context(ctx)
}

// CommittedOrg creates a verified user and their org in a Committed context.
func CommittedOrg(t testing.TB, ctx context.Context) (userID, orgID int64) {
	t.Helper()

	user, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}
	orgID, err = Accounts(t).CreateOrg(ctx, user.ID, user.Name)
	if err != nil {
		t.Fatal(err)
	}

	return user.ID, orgID
}

func emptyTestDatabase(t testing.TB, ownerURL string) {
	t.Helper()

	// The test's own context has ended by the time cleanups run.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	owner, err := db.Open(db.Config{URL: ownerURL, MaxConnections: 1}, postgres.Driver)
	if err != nil {
		t.Error(err)
		return
	}
	defer func() { _ = owner.Close() }()
	if _, err := owner.Exec(ctx, "truncate orgs, users restart identity cascade"); err != nil {
		t.Errorf("empty the test database: %v", err)
	}
}
