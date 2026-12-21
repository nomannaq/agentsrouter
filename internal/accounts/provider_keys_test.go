package accounts_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"

	"app/internal/accounts"
	"app/tests"
)

const (
	providerA = "test-provider-a"
	providerB = "test-provider-b"
)

func TestPutAndReplaceProviderKey(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	svc := tests.Accounts(t)

	first := []byte("synthetic-provider-value-0000-αβγδ")
	id := putProviderKey(t, ctx, svc, orgID, actor, providerA, first)
	listed := onlyProviderKey(t, ctx, svc, orgID)
	if listed.ID != id || listed.ProviderID != providerA || listed.Hint != "…αβγδ" ||
		listed.State != accounts.ProviderKeyUnverified || listed.CredentialRevision != 1 ||
		listed.CreatedAt.IsZero() || listed.UpdatedAt.IsZero() || listed.LastUsedAt != nil || listed.VerifiedAt != nil {
		t.Fatalf("unexpected key metadata: %+v", listed)
	}
	if strings.Contains(fmt.Sprintf("%+v", listed), string(first)) {
		t.Fatal("provider key metadata contains the full key")
	}

	tests.InOrg(t, ctx, orgID)
	before := sealedProviderKey(t, ctx, id)
	if len(before.kid) != 16 || len(before.ciphertext) == 0 || bytes.Contains(before.ciphertext, first) {
		t.Fatal("expected a sealed credential and a 16-byte kid")
	}

	second := []byte("short-example")
	if replacedID := putProviderKey(t, ctx, svc, orgID, actor, providerA, second); replacedID != id {
		t.Fatalf("replacement ID = %d, want %d", replacedID, id)
	}
	after := sealedProviderKey(t, ctx, id)
	if bytes.Equal(before.kid, after.kid) || bytes.Contains(after.ciphertext, second) {
		t.Fatal("replacement must use a fresh kid and sealed credential")
	}

	credential, err := svc.ProviderKeyForCall(ctx, orgID, providerA)
	if err != nil {
		t.Fatal(err)
	}
	if credential.ID != id || credential.CredentialRevision != 2 || !bytes.Equal(credential.Secret, second) {
		t.Fatal("call received the wrong replacement credential")
	}
	listed = onlyProviderKey(t, ctx, svc, orgID)
	if listed.CredentialRevision != 2 || listed.Hint != "" || listed.LastUsedAt != nil {
		t.Fatalf("unexpected replacement metadata: %+v", listed)
	}
	assertProviderAudit(t, ctx, orgID, owner.ID, id, accounts.AuditProviderKeyCreated, accounts.AuditProviderKeyReplaced)
}

func TestProviderKeyLifecycle(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	ownerActor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	admin := accounts.Actor{UserID: owner.ID, Role: accounts.RoleAdmin}
	svc := tests.Accounts(t)

	id := putProviderKey(t, ctx, svc, orgID, admin, providerA, []byte("initial-value"))
	for range 2 {
		if err := svc.DisableProviderKey(ctx, orgID, ownerActor, id); err != nil {
			t.Fatal(err)
		}
	}
	putProviderKey(t, ctx, svc, orgID, ownerActor, providerA, []byte("replacement-value"))
	key := onlyProviderKey(t, ctx, svc, orgID)
	if key.State != accounts.ProviderKeyDisabled || key.CredentialRevision != 2 {
		t.Fatalf("unexpected disabled replacement metadata: %+v", key)
	}
	if _, err := svc.ProviderKeyForCall(ctx, orgID, providerA); !errors.Is(err, accounts.ErrProviderKeyUnusable) {
		t.Fatalf("lookup while disabled = %v, want ErrProviderKeyUnusable", err)
	}
	for range 2 {
		if err := svc.EnableProviderKey(ctx, orgID, admin, id); err != nil {
			t.Fatal(err)
		}
	}
	if got := onlyProviderKey(t, ctx, svc, orgID).State; got != accounts.ProviderKeyUnverified {
		t.Fatalf("enabled state = %s, want unverified", got)
	}

	tests.InOrg(t, ctx, orgID)
	// Verification and rejection are later steps. Set the states directly to
	// exercise the documented behavior of enable, lookup and replacement.
	if _, err := db.Exec(ctx, "update provider_keys set state = 'active', verified_at = now() where id = ?", id); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ProviderKeyForCall(ctx, orgID, providerA); err != nil {
		t.Fatal(err)
	}
	if err := svc.EnableProviderKey(ctx, orgID, admin, id); !errors.Is(err, accounts.ErrProviderKeyTransition) {
		t.Fatalf("enable active key = %v, want ErrProviderKeyTransition", err)
	}
	if _, err := db.Exec(ctx, "update provider_keys set state = 'invalid' where id = ?", id); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ProviderKeyForCall(ctx, orgID, providerA); !errors.Is(err, accounts.ErrProviderKeyUnusable) {
		t.Fatalf("lookup while invalid = %v, want ErrProviderKeyUnusable", err)
	}
	if err := svc.EnableProviderKey(ctx, orgID, admin, id); !errors.Is(err, accounts.ErrProviderKeyTransition) {
		t.Fatalf("enable invalid key = %v, want ErrProviderKeyTransition", err)
	}
	putProviderKey(t, ctx, svc, orgID, ownerActor, providerA, []byte("fresh-value"))
	key = onlyProviderKey(t, ctx, svc, orgID)
	if key.State != accounts.ProviderKeyUnverified || key.VerifiedAt != nil {
		t.Fatalf("expected replacement to clear verification: %+v", key)
	}

	if err := svc.DeleteProviderKey(ctx, orgID, admin, id); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteProviderKey(ctx, orgID, admin, id); !errors.Is(err, accounts.ErrProviderKeyNotFound) {
		t.Fatalf("delete retry = %v, want ErrProviderKeyNotFound", err)
	}
	if _, err := svc.ProviderKeyForCall(ctx, orgID, providerA); !errors.Is(err, accounts.ErrProviderKeyNotFound) {
		t.Fatalf("lookup after delete = %v, want ErrProviderKeyNotFound", err)
	}
	assertProviderAudit(t, ctx, orgID, owner.ID, id, accounts.AuditProviderKeyDisabled, accounts.AuditProviderKeyEnabled, accounts.AuditProviderKeyDeleted)
}

func TestInvalidProviderKeyMustBeReplaced(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	svc := tests.Accounts(t)

	id := putProviderKey(t, ctx, svc, orgID, actor, providerA, []byte("initial-value"))
	tests.InOrg(t, ctx, orgID)
	if _, err := db.Exec(ctx, "update provider_keys set state = 'invalid' where id = ? and org_id = ?", id, orgID); err != nil {
		t.Fatal(err)
	}

	if err := svc.DisableProviderKey(ctx, orgID, actor, id); !errors.Is(err, accounts.ErrProviderKeyTransition) {
		t.Fatalf("disable invalid key = %v, want ErrProviderKeyTransition", err)
	}
	if got := onlyProviderKey(t, ctx, svc, orgID).State; got != accounts.ProviderKeyInvalid {
		t.Fatalf("state after refused disable = %s, want invalid", got)
	}

	putProviderKey(t, ctx, svc, orgID, actor, providerA, []byte("fresh-value"))
	if got := onlyProviderKey(t, ctx, svc, orgID).State; got != accounts.ProviderKeyUnverified {
		t.Fatalf("state after replacement = %s, want unverified", got)
	}
}

func TestProviderKeyWritesAreScopedAndRequireAdmin(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	otherOwner, otherOrg := tests.VerifiedUser(t, client)
	svc := tests.Accounts(t)
	ownerActor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	otherActor := accounts.Actor{UserID: otherOwner.ID, Role: accounts.RoleOwner}
	member := accounts.Actor{UserID: owner.ID, Role: accounts.RoleMember}
	key := []byte("synthetic-value")
	id := putProviderKey(t, ctx, svc, orgID, ownerActor, providerA, key)

	if _, err := svc.PutProviderKey(ctx, orgID, member, providerA, key); !errors.Is(err, accounts.ErrRoleTooHigh) {
		t.Fatalf("member put = %v, want ErrRoleTooHigh", err)
	}
	for name, write := range map[string]func(context.Context, int64, accounts.Actor, int64) error{
		"disable": svc.DisableProviderKey,
		"enable":  svc.EnableProviderKey,
		"delete":  svc.DeleteProviderKey,
	} {
		if err := write(ctx, otherOrg, otherActor, id); !errors.Is(err, accounts.ErrProviderKeyNotFound) {
			t.Errorf("other org %s = %v, want ErrProviderKeyNotFound", name, err)
		}
		if err := write(ctx, orgID, member, id); !errors.Is(err, accounts.ErrRoleTooHigh) {
			t.Errorf("member %s = %v, want ErrRoleTooHigh", name, err)
		}
	}
	tests.InOrg(t, ctx, otherOrg)
	if _, err := db.SelectOne[int64](ctx, "select id from provider_keys where id = ?", id); !db.IsNotFound(err) {
		t.Fatalf("direct read as another org = %v, want not found", err)
	}
	others, err := svc.ProviderKeys(ctx, otherOrg)
	if err != nil || len(others) != 0 {
		t.Fatalf("list for another org returned %d keys, err = %v", len(others), err)
	}
	row := onlyProviderKey(t, ctx, svc, orgID)
	if row.State != accounts.ProviderKeyUnverified || row.CredentialRevision != 1 {
		t.Fatalf("refused writes changed the saved row: %+v", row)
	}
}

func TestProviderKeyApprovalAndValidation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	svc := tests.Accounts(t)

	if _, err := svc.PutProviderKey(ctx, orgID, actor, "unknown-provider", nil); !errors.Is(err, accounts.ErrProviderNotAllowed) {
		t.Fatalf("put unapproved provider = %v, want ErrProviderNotAllowed", err)
	}
	if _, err := svc.ProviderKeyForCall(ctx, orgID, "unknown-provider"); !errors.Is(err, accounts.ErrProviderNotAllowed) {
		t.Fatalf("lookup unapproved provider = %v, want ErrProviderNotAllowed", err)
	}
	for name, key := range map[string][]byte{
		"empty":                 nil,
		"long":                  bytes.Repeat([]byte{'a'}, 4097),
		"newline":               []byte("synthetic\nvalue"),
		"space":                 []byte("synthetic value"),
		"DEL":                   {0x7f},
		"UTF-8":                 {0xff},
		"percent":               []byte("synthetic%value"),
		"backslash":             []byte(`synthetic\value`),
		"replacement character": []byte("synthetic\uFFFDvalue"),
	} {
		_, err := svc.PutProviderKey(ctx, orgID, actor, providerA, key)
		if !errors.Is(err, accounts.ErrInvalidProviderKey) {
			t.Errorf("%s: expected ErrInvalidProviderKey", name)
			continue
		}
		if len(key) > 0 && strings.Contains(err.Error(), string(key)) {
			t.Errorf("%s: validation error contains the input", name)
		}
	}

	putProviderKey(t, ctx, svc, orgID, actor, providerB, bytes.Repeat([]byte{'a'}, 4096))
	putProviderKey(t, ctx, svc, orgID, actor, providerA, []byte("a"))
	keys, err := svc.ProviderKeys(ctx, orgID)
	if err != nil || len(keys) != 2 || keys[0].ProviderID != providerA || keys[1].ProviderID != providerB {
		t.Fatal("expected both valid boundary-length keys, in provider ID order")
	}
}

func TestProviderKeyRejectsCiphertextFromAnotherRow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	svc := tests.Accounts(t)

	a := putProviderKey(t, ctx, svc, orgID, actor, providerA, []byte("synthetic-value-a"))
	b := putProviderKey(t, ctx, svc, orgID, actor, providerB, []byte("synthetic-value-b"))
	tests.InOrg(t, ctx, orgID)
	first, second := sealedProviderKey(t, ctx, a), sealedProviderKey(t, ctx, b)
	for id, ciphertext := range map[int64][]byte{a: second.ciphertext, b: first.ciphertext} {
		if _, err := db.Exec(ctx, "update provider_keys set ciphertext = ? where id = ? and org_id = ?", ciphertext, id, orgID); err != nil {
			t.Fatal(err)
		}
	}
	for _, provider := range []string{providerA, providerB} {
		if _, err := svc.ProviderKeyForCall(ctx, orgID, provider); !errors.Is(err, accounts.ErrSealedKey) {
			t.Fatalf("%s: swapped ciphertext lookup = %v, want ErrSealedKey", provider, err)
		}
	}
}

func TestProviderKeyStateCheckMatchesGo(t *testing.T) {
	ctx := tests.New(t).Context()
	def, err := db.SelectOne[string](ctx, `
		select pg_get_constraintdef(oid) from pg_constraint
		where conrelid = 'provider_keys'::regclass and conname = 'provider_keys_state_check'`)
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]bool{
		string(accounts.ProviderKeyUnverified): true,
		string(accounts.ProviderKeyActive):     true,
		string(accounts.ProviderKeyInvalid):    true,
		string(accounts.ProviderKeyDisabled):   true,
	}
	if !sameSet(quoted(def), states) {
		t.Fatalf("Postgres constraint = %q, want states %v", def, states)
	}
}

func TestProviderCredentialFormat(t *testing.T) {
	secret := []byte("synthetic-value-for-format")
	credential := accounts.ProviderCredential{ID: 1, CredentialRevision: 2, Secret: secret}
	for _, format := range []string{"%v", "%+v", "%#v", "%s", "%x", "%d"} {
		out := fmt.Sprintf(format, credential)
		for _, raw := range []string{string(secret), fmt.Sprintf("%x", secret), fmt.Sprintf("%v", secret), fmt.Sprintf("%#v", secret)} {
			if strings.Contains(out, raw) {
				t.Errorf("format %s contains the secret", format)
			}
		}
	}
}

func TestNewRejectsMissingProviderApproval(t *testing.T) {
	keyring, err := accounts.NewKeyring(1, map[uint8][]byte{1: make([]byte, 32)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := accounts.New(make([]byte, 32), keyring, nil); !errors.Is(err, accounts.ErrMissingProviderApproval) {
		t.Fatalf("New without provider approval = %v, want ErrMissingProviderApproval", err)
	}
}

func putProviderKey(t *testing.T, ctx context.Context, svc *accounts.Service, orgID int64, actor accounts.Actor, provider string, key []byte) int64 {
	t.Helper()
	id, err := svc.PutProviderKey(ctx, orgID, actor, provider, key)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func onlyProviderKey(t *testing.T, ctx context.Context, svc *accounts.Service, orgID int64) accounts.ProviderKey {
	t.Helper()
	keys, err := svc.ProviderKeys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 {
		t.Fatalf("got %d provider keys, want 1", len(keys))
	}
	return keys[0]
}

func sealedProviderKey(t *testing.T, ctx context.Context, id int64) struct{ kid, ciphertext []byte } {
	t.Helper()
	var row struct {
		Kid        []byte `db:"kid"`
		Ciphertext []byte `db:"ciphertext"`
	}
	if err := db.SelectOneInto(ctx, &row, "select kid, ciphertext from provider_keys where id = ?", id); err != nil {
		t.Fatal(err)
	}
	return struct{ kid, ciphertext []byte }{row.Kid, row.Ciphertext}
}

func assertProviderAudit(t *testing.T, ctx context.Context, orgID, actorID, keyID int64, actions ...accounts.AuditAction) {
	t.Helper()
	rows := auditEvents(t, ctx, orgID)
	for _, action := range actions {
		if got := countAction(rows, action); got != 1 {
			t.Fatalf("audit count for %s = %d, want 1", action, got)
		}
		event := findEvent(t, rows, action)
		wantEvent(t, event, action, actorID, keyID, "")
		if event.TargetLabel == nil || *event.TargetLabel != providerA {
			t.Fatalf("provider key audit %s = %+v, want provider %s", action, event, providerA)
		}
	}
}

// Many people disable the same key at once: it is disabled and logged once.
func TestConcurrentProviderKeyTransition(t *testing.T) {
	ctx := tests.Committed(t)
	svc := tests.Accounts(t)
	ownerID, orgID := tests.CommittedOrg(t, ctx)
	actor := accounts.Actor{UserID: ownerID, Role: accounts.RoleOwner}
	id, err := svc.PutProviderKey(ctx, orgID, actor, providerA, []byte("synthetic-key"))
	if err != nil {
		t.Fatal(err)
	}

	var running sync.WaitGroup
	for range 10 {
		running.Go(func() {
			if err := svc.DisableProviderKey(ctx, orgID, actor, id); err != nil {
				t.Errorf("disable: %v", err)
			}
		})
	}
	running.Wait()

	events, err := svc.AuditEvents(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	disabled := 0
	for _, event := range events {
		if event.Action == accounts.AuditProviderKeyDisabled {
			disabled++
		}
	}
	if disabled != 1 {
		t.Errorf("disabled events = %d, want 1", disabled)
	}
}
