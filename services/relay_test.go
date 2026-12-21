package services_test

import (
	"errors"
	"testing"

	"go.laravel.com/db"

	"app/internal/accounts"
	"app/internal/relay"
	"app/services"
	"app/tests"
)

func TestRelayCredentials(t *testing.T) {
	const provider = "test-provider-a"
	client := tests.New(t)
	ctx := client.Context()
	owner, org := tests.VerifiedUser(t, client)
	_, other := tests.VerifiedUser(t, client)
	svc := tests.Accounts(t)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	adapter := services.RelayCredentialsForTest(svc)
	id, err := svc.PutProviderKey(ctx, org, actor, provider, []byte("synthetic-key"))
	if err != nil {
		t.Fatal(err)
	}
	tests.InOrg(t, ctx, org)
	got, err := adapter.ProviderKey(ctx, org, provider)
	defer clear(got.Secret)
	if err != nil || got.ID != id || got.Revision != 1 || string(got.Secret) != "synthetic-key" {
		t.Fatalf("unexpected credential: %v, %v", got, err)
	}

	for _, tc := range []struct {
		org      int64
		provider string
	}{
		{other, provider},
		{org, "test-provider-b"},
		{org, "unapproved"},
	} {
		key, err := adapter.ProviderKey(ctx, tc.org, tc.provider)
		if !errors.Is(err, relay.ErrNoCredential) || len(key.Secret) != 0 {
			t.Fatalf("expected no credential: %v, %v", key, err)
		}
	}
	for _, state := range []accounts.ProviderKeyState{accounts.ProviderKeyDisabled, accounts.ProviderKeyInvalid} {
		if state == accounts.ProviderKeyDisabled {
			if err := svc.DisableProviderKey(ctx, org, actor, id); err != nil {
				t.Fatal(err)
			}
		} else if _, err := db.Exec(ctx, "update provider_keys set state = ? where id = ?", state, id); err != nil {
			t.Fatal(err)
		}
		key, err := adapter.ProviderKey(ctx, org, provider)
		if !errors.Is(err, relay.ErrNoCredential) || len(key.Secret) != 0 {
			t.Fatalf("%s key was not refused: %v, %v", state, key, err)
		}
	}

	// An out-of-range version makes opening a usable row fail in accounts.
	if _, err := db.Exec(ctx, "update provider_keys set state = ?, key_version = 256 where id = ?", accounts.ProviderKeyUnverified, id); err != nil {
		t.Fatal(err)
	}
	key, err := adapter.ProviderKey(ctx, org, provider)
	if !errors.Is(err, accounts.ErrSealedKey) || errors.Is(err, relay.ErrNoCredential) || len(key.Secret) != 0 {
		t.Fatalf("expected the original accounts error: %v, %v", key, err)
	}
}
