package accounts_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/internal/accounts"
	"app/models"
	"app/tests"
)

func TestCreatePersonalOrg(t *testing.T) {
	client := tests.New(t)
	user, orgID := createPersonalOrg(t, client, "Ada")

	err := accounts.InOrg(client.Context(), orgID, func(ctx context.Context) error {
		name, err := db.SelectOne[string](ctx, "select name from orgs where id = ?", orgID)
		if err != nil {
			return err
		}
		if name != "Ada" {
			t.Fatalf("org name = %q, want Ada", name)
		}

		type membership struct {
			UserID int64  `db:"user_id"`
			Role   string `db:"role"`
		}
		rows, err := db.Select[membership](ctx, "select user_id, role from memberships where org_id = ?", orgID)
		if err != nil {
			return err
		}
		if len(rows) != 1 || rows[0].UserID != user.ID || rows[0].Role != string(accounts.RoleOwner) {
			t.Fatalf("memberships = %+v, want one owner membership for user %d", rows, user.ID)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestOrgRowsAreHiddenWithoutTheSetting(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, orgA := createPersonalOrg(t, client, "A")
	createPersonalOrg(t, client, "B")

	if got := count(t, ctx, "select count(*) from orgs"); got != 0 {
		t.Fatalf("orgs = %d, want 0", got)
	}
	if got := count(t, ctx, "select count(*) from memberships"); got != 0 {
		t.Fatalf("memberships = %d, want 0", got)
	}

	if err := accounts.InOrg(ctx, orgA, func(ctx context.Context) error {
		if got := count(t, ctx, "select count(*) from orgs"); got != 1 {
			t.Fatalf("orgs inside InOrg = %d, want 1", got)
		}

		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// The setting set inside that transaction must not survive it: ''::bigint errors.
	if got, err := db.SelectOne[int64](ctx, "select count(*) from orgs"); err != nil || got != 0 {
		t.Fatalf("orgs after InOrg = %d, %v; want 0, nil", got, err)
	}
}

func TestInOrgHidesTheOtherOrg(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	userA, orgA := createPersonalOrg(t, client, "A")
	userB, orgB := createPersonalOrg(t, client, "B")

	err := accounts.InOrg(ctx, orgA, func(ctx context.Context) error {
		if got := count(t, ctx, "select count(*) from orgs"); got != 1 {
			t.Fatalf("orgs = %d, want 1", got)
		}
		if _, err := db.SelectOne[int64](ctx, "select id from orgs where id = ?", orgB); !db.IsNotFound(err) {
			t.Fatalf("org B visible: %v", err)
		}
		if got := count(t, ctx, "select count(*) from memberships"); got != 1 {
			t.Fatalf("memberships = %d, want 1", got)
		}
		if got, err := db.SelectOne[int64](ctx, "select count(*) from memberships where user_id = ?", userB.ID); err != nil || got != 0 {
			t.Fatalf("org B memberships = %d, %v; want 0, nil", got, err)
		}

		err := db.Transaction(ctx, func(ctx context.Context) error {
			_, err := db.Exec(ctx,
				"insert into memberships (org_id, user_id, role) values (?, ?, ?)",
				orgB, userA.ID, string(accounts.RoleMember),
			)

			return err
		})
		var queryErr *db.QueryError
		if !errors.As(err, &queryErr) || queryErr.Code != "42501" {
			t.Fatalf("insert membership for org B: %v, want SQLSTATE 42501", err)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestInOrgRestoresTheOuterOrg(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, orgA := createPersonalOrg(t, client, "A")
	_, orgB := createPersonalOrg(t, client, "B")

	err := accounts.InOrg(ctx, orgA, func(ctx context.Context) error {
		if err := accounts.InOrg(ctx, orgB, func(ctx context.Context) error {
			wantOnly(t, ctx, orgB)

			return nil
		}); err != nil {
			return err
		}
		wantOnly(t, ctx, orgA)

		stop := errors.New("stop")
		err := accounts.InOrg(ctx, orgB, func(ctx context.Context) error {
			return stop
		})
		if !errors.Is(err, stop) {
			t.Fatalf("inner error = %v, want stop", err)
		}
		wantOnly(t, ctx, orgA)

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestOrgIDs(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)

	user := client.Create(factories.User)
	other := client.Create(factories.User)
	none := client.Create(factories.User)

	got, err := svc.OrgIDs(ctx, none.ID)
	if err != nil || len(got) != 0 {
		t.Fatalf("orgs = %v, %v; want none", got, err)
	}

	first, err := svc.CreatePersonalOrg(ctx, user.ID, "First")
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.CreatePersonalOrg(ctx, user.ID, "Second")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreatePersonalOrg(ctx, other.ID, "Other"); err != nil {
		t.Fatal(err)
	}

	got, err = svc.OrgIDs(ctx, user.ID)
	if err != nil || len(got) != 2 || got[0] != first || got[1] != second {
		t.Fatalf("orgs = %v, %v; want [%d %d]", got, err, first, second)
	}
}

func TestRole(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user, orgID := createPersonalOrg(t, client, "Ada")
	other := client.Create(factories.User)
	svc := tests.Accounts(t)

	role, err := svc.Role(ctx, orgID, user.ID)
	if err != nil || role != accounts.RoleOwner {
		t.Fatalf("role = %q, %v; want owner", role, err)
	}

	if _, err := svc.Role(ctx, orgID, other.ID); !errors.Is(err, accounts.ErrNotMember) {
		t.Fatalf("other user: %v, want ErrNotMember", err)
	}

	if err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update orgs set deleted_at = ? where id = ?", date.Now(ctx), orgID)

		return err
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Role(ctx, orgID, user.ID); !errors.Is(err, accounts.ErrNotMember) {
		t.Fatalf("deleted org: %v, want ErrNotMember", err)
	}
}

func TestParseRole(t *testing.T) {
	for _, role := range []accounts.Role{accounts.RoleOwner, accounts.RoleAdmin, accounts.RoleMember} {
		got, err := accounts.ParseRole(string(role))
		if err != nil || got != role {
			t.Fatalf("ParseRole(%q) = %q, %v", role, got, err)
		}
	}

	got, err := accounts.ParseRole("nope")
	if got != "" || !errors.Is(err, accounts.ErrInvalidRole) || err.Error() != `accounts: parse role: invalid role: "nope"` {
		t.Fatalf("ParseRole(%q) = %q, %v", "nope", got, err)
	}
}

func TestCreateKeyAuthenticates(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	user, orgID := createPersonalOrg(t, client, "Ada")

	key, id, err := svc.CreateKey(ctx, orgID, user.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	gotOrg, gotID, err := svc.Authenticate(ctx, key)
	if err != nil || gotOrg != orgID || gotID != id {
		t.Fatalf("Authenticate = %d, %d, %v; want %d, %d, nil", gotOrg, gotID, err, orgID, id)
	}

	until := time.Now().Add(time.Hour)
	expiring, expiringID, err := svc.CreateKey(ctx, orgID, user.ID, "expiring", &until)
	if err != nil {
		t.Fatal(err)
	}
	gotOrg, gotID, err = svc.Authenticate(ctx, expiring)
	if err != nil || gotOrg != orgID || gotID != expiringID {
		t.Fatalf("expiring key = %d, %d, %v; want %d, %d, nil", gotOrg, gotID, err, orgID, expiringID)
	}

	err = accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		type stored struct {
			Hash          string `db:"hash"`
			DisplayPrefix string `db:"display_prefix"`
			HashVersion   int16  `db:"hash_version"`
		}
		row, err := db.SelectOne[stored](ctx, "select hash, display_prefix, hash_version from api_keys where id = ?", id)
		if err != nil {
			return err
		}
		if row.Hash == "" || row.Hash == key {
			t.Fatal("stored hash is empty or equal to the key")
		}
		if row.DisplayPrefix != key[:12] {
			t.Fatalf("display_prefix = %q, want the first 12 characters", row.DisplayPrefix)
		}
		if row.HashVersion != 1 {
			t.Fatalf("hash_version = %d, want 1", row.HashVersion)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := svc.Authenticate(ctx, "nope"); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("malformed key: %v, want ErrInvalidKey", err)
	}
	if _, _, err := svc.Authenticate(ctx, accounts.NewKey(rand.Text())); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("unknown key: %v, want ErrInvalidKey", err)
	}
}

func TestUnusableKeysAreRejected(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	user, orgID := createPersonalOrg(t, client, "Ada")

	revoked, revokedID, err := svc.CreateKey(ctx, orgID, user.ID, "revoked", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeKey(ctx, orgID, revokedID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Authenticate(ctx, revoked); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("revoked: %v, want ErrInvalidKey", err)
	}

	past := time.Now().Add(-time.Hour)
	expired, _, err := svc.CreateKey(ctx, orgID, user.ID, "expired", &past)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Authenticate(ctx, expired); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("expired: %v, want ErrInvalidKey", err)
	}

	doomed, _, err := svc.CreateKey(ctx, orgID, user.ID, "doomed", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update orgs set deleted_at = ? where id = ?", date.Now(ctx), orgID)

		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Authenticate(ctx, doomed); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("deleted org: %v, want ErrInvalidKey", err)
	}
}

func TestKeysAreScopedToTheOrg(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	userA, orgA := createPersonalOrg(t, client, "A")
	userB, orgB := createPersonalOrg(t, client, "B")

	_, first, err := svc.CreateKey(ctx, orgA, userA.ID, "first", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, second, err := svc.CreateKey(ctx, orgA, userA.ID, "second", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, foreign, err := svc.CreateKey(ctx, orgB, userB.ID, "foreign", nil)
	if err != nil {
		t.Fatal(err)
	}

	got, err := svc.Keys(ctx, orgA)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, len(got))
	for i, key := range got {
		ids[i] = key.ID
	}
	if len(got) != 2 || got[0].ID != second || got[1].ID != first {
		t.Fatalf("keys = %v, want [%d %d]", ids, second, first)
	}
	for _, key := range got {
		if key.ID == foreign {
			t.Fatalf("org A lists org B's key %d", foreign)
		}
	}
}

func TestRevokeKey(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	userA, orgA := createPersonalOrg(t, client, "A")
	userB, orgB := createPersonalOrg(t, client, "B")

	_, id, err := svc.CreateKey(ctx, orgA, userA.ID, "mine", nil)
	if err != nil {
		t.Fatal(err)
	}
	other, otherID, err := svc.CreateKey(ctx, orgB, userB.ID, "theirs", nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := svc.RevokeKey(ctx, orgA, id); err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeKey(ctx, orgA, id); err != nil {
		t.Fatalf("second revoke: %v, want nil", err)
	}
	if err := svc.RevokeKey(ctx, orgA, otherID); !errors.Is(err, accounts.ErrKeyNotFound) {
		t.Fatalf("revoke org B's key from org A: %v, want ErrKeyNotFound", err)
	}
	if _, _, err := svc.Authenticate(ctx, other); err != nil {
		t.Fatalf("org B's key after the refused revoke: %v", err)
	}

	listed, err := svc.Keys(ctx, orgA)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != id || listed[0].RevokedAt == nil {
		t.Fatal("revoked key is not listed as revoked")
	}
}

func TestAuthenticateTouchesLastUsedAtOnceAMinute(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	user, orgID := createPersonalOrg(t, client, "Ada")

	key, id, err := svc.CreateKey(ctx, orgID, user.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := lastUsedAt(t, svc, ctx, orgID, id); got != nil {
		t.Fatalf("last_used_at before authenticate = %v, want nil", got)
	}
	if _, _, err := svc.Authenticate(ctx, key); err != nil {
		t.Fatal(err)
	}
	first := lastUsedAt(t, svc, ctx, orgID, id)
	if first == nil {
		t.Fatal("last_used_at was not set")
	}
	if _, _, err := svc.Authenticate(ctx, key); err != nil {
		t.Fatal(err)
	}
	second := lastUsedAt(t, svc, ctx, orgID, id)
	if second == nil || !second.Equal(*first) {
		t.Fatalf("last_used_at = %v after a second call, want %v", second, first)
	}
}

func TestNewRejectsAShortKeySecret(t *testing.T) {
	if _, err := accounts.New(bytes.Repeat([]byte{1}, 31)); !errors.Is(err, accounts.ErrWeakKeySecret) {
		t.Fatalf("31 bytes: %v, want ErrWeakKeySecret", err)
	}
	if _, err := accounts.New(bytes.Repeat([]byte{1}, 32)); err != nil {
		t.Fatalf("32 bytes: %v", err)
	}
}

func lastUsedAt(t *testing.T, svc *accounts.Service, ctx context.Context, orgID, keyID int64) *time.Time {
	t.Helper()

	keys, err := svc.Keys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range keys {
		if key.ID == keyID {
			return key.LastUsedAt
		}
	}
	t.Fatalf("key %d is not listed", keyID)

	return nil
}

func createPersonalOrg(t *testing.T, client *laraveltest.Client, name string) (models.User, int64) {
	t.Helper()

	user := client.Create(factories.User)
	orgID, err := tests.Accounts(t).CreatePersonalOrg(client.Context(), user.ID, name)
	if err != nil {
		t.Fatal(err)
	}

	return user, orgID
}

func count(t *testing.T, ctx context.Context, query string) int64 {
	t.Helper()

	n, err := db.SelectOne[int64](ctx, query)
	if err != nil {
		t.Fatal(err)
	}

	return n
}

func wantOnly(t *testing.T, ctx context.Context, orgID int64) {
	t.Helper()

	if got := count(t, ctx, "select count(*) from orgs"); got != 1 {
		t.Fatalf("orgs = %d, want 1", got)
	}
	if got := count(t, ctx, "select count(*) from memberships"); got != 1 {
		t.Fatalf("memberships = %d, want 1", got)
	}
	id, err := db.SelectOne[int64](ctx, "select id from orgs")
	if err != nil {
		t.Fatal(err)
	}
	if id != orgID {
		t.Fatalf("visible org = %d, want %d", id, orgID)
	}
}
