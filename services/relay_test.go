package services_test

import (
	"errors"
	"testing"

	"go.laravel.com/db"

	"app/internal/accounts"
	"app/internal/catalog"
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
	adapter := services.RelayCredentials(svc, services.From(ctx).Linking)
	id, err := svc.PutProviderKey(ctx, org, actor, provider, []byte("synthetic-key"))
	if err != nil {
		t.Fatal(err)
	}
	tests.InOrg(t, ctx, org)
	got, err := adapter.Credential(ctx, org, 0, catalog.Provider{ID: provider})
	defer clear(got.Secret)
	if err != nil {
		t.Fatalf("Credential: got error %v, want nil", err)
	}
	if got.ID != id {
		t.Errorf("credential ID: got %d, want %d", got.ID, id)
	}
	if got.Revision != 1 {
		t.Errorf("credential revision: got %d, want 1", got.Revision)
	}
	if string(got.Secret) != "synthetic-key" {
		t.Error("credential secret differs from the stored test key")
	}

	// A replacement keeps the ID and advances the revision.
	if _, err := svc.PutProviderKey(ctx, org, actor, provider, []byte("replacement-test-key")); err != nil {
		t.Fatal(err)
	}
	if err := adapter.ReportUse(ctx, org, got, catalog.KeyRejected); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("provider_keys", db.Values{"id": id, "state": "unverified"})
	got.Revision++
	if err := adapter.ReportUse(ctx, org, got, catalog.KeyValid); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("provider_keys", db.Values{"id": id, "state": "active"})

	for _, tc := range []struct {
		org      int64
		provider string
	}{
		{other, provider},
		{org, "test-provider-b"},
		{org, "unapproved"},
	} {
		key, err := adapter.Credential(ctx, tc.org, 0, catalog.Provider{ID: tc.provider})
		if !errors.Is(err, relay.ErrNoCredential) {
			t.Errorf("org %d, provider %q: got error %v, want %v", tc.org, tc.provider, err, relay.ErrNoCredential)
		}
		if len(key.Secret) != 0 {
			t.Errorf("org %d, provider %q: got secret length %d, want 0", tc.org, tc.provider, len(key.Secret))
		}
	}
	for _, tc := range []struct {
		state accounts.ProviderKeyState
		setup func() error
	}{
		{accounts.ProviderKeyDisabled, func() error {
			return svc.DisableProviderKey(ctx, org, actor, id)
		}},
		{accounts.ProviderKeyInvalid, func() error {
			_, err := db.Exec(ctx, "update provider_keys set state = ? where id = ?", accounts.ProviderKeyInvalid, id)
			return err
		}},
	} {
		if err := tc.setup(); err != nil {
			t.Fatalf("set key state to %s: %v", tc.state, err)
		}
		key, err := adapter.Credential(ctx, org, 0, catalog.Provider{ID: provider})
		if !errors.Is(err, relay.ErrNoCredential) {
			t.Errorf("%s key: got error %v, want %v", tc.state, err, relay.ErrNoCredential)
		}
		if len(key.Secret) != 0 {
			t.Errorf("%s key: got secret length %d, want 0", tc.state, len(key.Secret))
		}
	}

	// An out-of-range version makes opening a usable row fail in accounts.
	if _, err := db.Exec(ctx, "update provider_keys set state = ?, key_version = 256 where id = ?", accounts.ProviderKeyUnverified, id); err != nil {
		t.Fatal(err)
	}
	key, err := adapter.Credential(ctx, org, 0, catalog.Provider{ID: provider})
	if !errors.Is(err, accounts.ErrSealedKey) {
		t.Errorf("unopenable key: got error %v, want %v", err, accounts.ErrSealedKey)
	}
	if errors.Is(err, relay.ErrNoCredential) {
		t.Errorf("unopenable key: got error matching %v, want the original accounts error", relay.ErrNoCredential)
	}
	if len(key.Secret) != 0 {
		t.Errorf("unopenable key: got secret length %d, want 0", len(key.Secret))
	}
}
