package accounts_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/internal/accounts"
	"app/tests"
)

func TestKeyStateCheckMatchesGo(t *testing.T) {
	def, err := db.SelectOne[string](tests.New(t).Context(), `
		select pg_get_constraintdef(oid) from pg_constraint
		where conrelid = 'api_keys'::regclass and conname = 'api_keys_state_check'`)
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]bool{
		string(accounts.KeyActive): true, string(accounts.KeyDisabled): true, string(accounts.KeyRevoked): true,
	}
	if !sameSet(quoted(def), states) {
		t.Fatalf("Postgres constraint = %q, want states %v", def, states)
	}
}

func TestKeyStatus(t *testing.T) {
	now := time.Now()
	past, future := now.Add(-time.Second), now.Add(time.Second)
	for _, c := range []struct {
		state   accounts.KeyState
		expires *time.Time
		want    accounts.KeyStatus
	}{
		{accounts.KeyActive, nil, accounts.KeyStatusActive},
		{accounts.KeyActive, &future, accounts.KeyStatusActive},
		{accounts.KeyActive, &now, accounts.KeyStatusExpired},
		{accounts.KeyActive, &past, accounts.KeyStatusExpired},
		{accounts.KeyDisabled, nil, accounts.KeyStatusDisabled},
		{accounts.KeyDisabled, &future, accounts.KeyStatusDisabled},
		{accounts.KeyDisabled, &past, accounts.KeyStatusExpired},
		{accounts.KeyRevoked, nil, accounts.KeyStatusDeleted},
		{accounts.KeyRevoked, &past, accounts.KeyStatusDeleted},
		{"", nil, accounts.KeyStatusDisabled}, // Never active by accident.
	} {
		if got := (accounts.Key{State: c.state, ExpiresAt: c.expires}).Status(now); got != c.want {
			t.Errorf("%q until %v = %s, want %s", c.state, c.expires, got, c.want)
		}
	}
}

func TestADisabledKeyStopsUntilItIsEnabled(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	user, org := createOrg(t, ctx, client, "Ada")
	secret, id, err := svc.CreateKey(ctx, org, user.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}

	for range 2 { // The second time changes nothing.
		if err := svc.DisableKey(ctx, org, user.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := svc.Authenticate(ctx, secret, ""); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("disabled: %v, want ErrInvalidKey", err)
	}
	for range 2 {
		if err := svc.EnableKey(ctx, org, user.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := svc.Authenticate(ctx, secret, ""); err != nil {
		t.Fatalf("enabled again: %v", err)
	}

	events := auditEvents(t, ctx, org)
	for _, action := range []accounts.AuditAction{accounts.AuditKeyDisabled, accounts.AuditKeyEnabled} {
		if n := countAction(events, action); n != 1 {
			t.Errorf("%s = %d, want 1", action, n)
		}
		wantLabel(t, findEvent(t, events, action).TargetLabel, "ci")
	}

	// A disabled key can be deleted, and then nothing brings it back.
	if err := svc.DisableKey(ctx, org, user.ID, id); err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeKey(ctx, org, user.ID, id); err != nil {
		t.Fatal(err)
	}
	if err := svc.EnableKey(ctx, org, user.ID, id); !errors.Is(err, accounts.ErrKeyNotFound) {
		t.Errorf("enable a deleted key: %v, want ErrKeyNotFound", err)
	}
	if _, _, err := svc.Authenticate(ctx, secret, ""); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Errorf("deleted: %v, want ErrInvalidKey", err)
	}
}

func TestKeysThatCannotBeSwitched(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	user, org := createOrg(t, ctx, client, "Ada")
	other, otherOrg := createOrg(t, ctx, client, "Bob")
	past := time.Now().Add(-time.Hour)
	_, expired, err := svc.CreateKey(ctx, org, user.ID, "expired", &past)
	if err != nil {
		t.Fatal(err)
	}
	theirs := createKey(t, ctx, svc, otherOrg, other.ID)
	var app struct {
		ID int64 `db:"id"`
	}
	if err := accounts.InOrg(ctx, org, func(ctx context.Context) error {
		return db.SelectOneInto(ctx, &app, `
			insert into api_keys (org_id, name, display_prefix, kind, oauth_client_id, created_by, created_at)
			values (?, 'Claude', '', 'app', 'https://claude.example/app', ?, now()) returning id`, org, user.ID)
	}); err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]struct {
		id   int64
		want error
	}{
		"expired":       {expired, accounts.ErrInvalidTransition},
		"another org's": {theirs, accounts.ErrKeyNotFound},
		"an app":        {app.ID, accounts.ErrKeyNotFound},
		"unknown":       {0, accounts.ErrKeyNotFound},
	} {
		if err := svc.DisableKey(ctx, org, user.ID, c.id); !errors.Is(err, c.want) {
			t.Errorf("disable %s: %v, want %v", name, err, c.want)
		}
		if err := svc.EnableKey(ctx, org, user.ID, c.id); !errors.Is(err, c.want) {
			t.Errorf("enable %s: %v, want %v", name, err, c.want)
		}
	}
}

// Many people disable and delete the same key at once: each happens at most
// once, and the key ends up deleted.
func TestConcurrentKeyTransitions(t *testing.T) {
	ctx := tests.Committed(t)
	svc := tests.Accounts(t)
	owner, org := tests.CommittedOrg(t, ctx)
	_, id, err := svc.CreateKey(ctx, org, owner, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}

	var running sync.WaitGroup
	for range 5 {
		running.Go(func() {
			if err := svc.DisableKey(ctx, org, owner, id); err != nil && !errors.Is(err, accounts.ErrKeyNotFound) {
				t.Errorf("disable: %v", err)
			}
		})
		running.Go(func() {
			if err := svc.RevokeKey(ctx, org, owner, id); err != nil {
				t.Errorf("revoke: %v", err)
			}
		})
	}
	running.Wait()

	keys, err := svc.Keys(ctx, org)
	if err != nil || len(keys) != 1 || keys[0].State != accounts.KeyRevoked || keys[0].RevokedAt == nil {
		t.Fatalf("keys = %+v, %v", keys, err)
	}
	events, err := svc.AuditEvents(ctx, org)
	if err != nil {
		t.Fatal(err)
	}
	if n := countAction(events, accounts.AuditKeyRevoked); n != 1 {
		t.Errorf("revoked %d times, want 1", n)
	}
	if n := countAction(events, accounts.AuditKeyDisabled); n > 1 {
		t.Errorf("disabled %d times, want at most 1", n)
	}
}
