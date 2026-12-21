package accounts_test

import (
	"context"
	"errors"
	"testing"

	"app/internal/accounts"
	"app/internal/catalog"
	"app/tests"
)

const checkedKey = "synthetic-checked-key-0001"

// answer is a CheckKey that records what it was asked and replies status.
func answer(status catalog.KeyStatus, err error, calls *[]string) accounts.CheckKey {
	return func(_ context.Context, providerID string, secret []byte) (catalog.KeyStatus, error) {
		*calls = append(*calls, providerID+" "+string(secret))
		return status, err
	}
}

func TestVerifyProviderKeyRecordsTheAnswer(t *testing.T) {
	for _, tc := range []struct {
		status   catalog.KeyStatus
		want     accounts.ProviderKeyState
		verified bool
	}{
		{catalog.KeyValid, accounts.ProviderKeyActive, true},
		{catalog.KeyRejected, accounts.ProviderKeyInvalid, false},
		{catalog.KeyUnknown, accounts.ProviderKeyUnverified, false},
	} {
		t.Run(string(tc.status), func(t *testing.T) {
			client := tests.New(t)
			ctx := client.Context()
			owner, orgID := tests.VerifiedUser(t, client)
			svc := tests.Accounts(t)
			id := putProviderKey(t, ctx, svc, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, providerA, []byte(checkedKey))

			var calls []string
			for range 2 { // safe to run twice
				if err := svc.VerifyProviderKey(ctx, orgID, id, answer(tc.status, nil, &calls)); err != nil {
					t.Fatal(err)
				}
			}
			key := onlyProviderKey(t, ctx, svc, orgID)
			if key.State != tc.want || (key.VerifiedAt != nil) != tc.verified {
				t.Fatalf("state %s, verified_at %v; want %s, verified %v", key.State, key.VerifiedAt, tc.want, tc.verified)
			}
			if len(calls) == 0 || calls[0] != providerA+" "+checkedKey {
				t.Fatalf("check got %v, want the opened key for %s", calls, providerA)
			}
			// Once answered, a second run doesn't ask again; an unknown answer may.
			if wantCalls := map[bool]int{true: 2, false: 1}[tc.status == catalog.KeyUnknown]; len(calls) != wantCalls {
				t.Fatalf("checked %d times, want %d", len(calls), wantCalls)
			}
		})
	}
}

func TestVerifyProviderKeyLeavesAChangedKeyAlone(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(ctx context.Context, svc *accounts.Service, orgID int64, actor accounts.Actor, id int64) error
		want   accounts.ProviderKeyState
	}{
		{"replaced", func(ctx context.Context, svc *accounts.Service, orgID int64, actor accounts.Actor, _ int64) error {
			_, err := svc.PutProviderKey(ctx, orgID, actor, providerA, []byte("synthetic-replacement-0002"))
			return err
		}, accounts.ProviderKeyUnverified},
		{"disabled", func(ctx context.Context, svc *accounts.Service, orgID int64, actor accounts.Actor, id int64) error {
			return svc.DisableProviderKey(ctx, orgID, actor, id)
		}, accounts.ProviderKeyDisabled},
		{"deleted", func(ctx context.Context, svc *accounts.Service, orgID int64, actor accounts.Actor, id int64) error {
			return svc.DeleteProviderKey(ctx, orgID, actor, id)
		}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			ctx := client.Context()
			owner, orgID := tests.VerifiedUser(t, client)
			actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
			svc := tests.Accounts(t)
			id := putProviderKey(t, ctx, svc, orgID, actor, providerA, []byte(checkedKey))

			// The key changes while the provider is answering about the old one.
			check := func(ctx context.Context, _ string, _ []byte) (catalog.KeyStatus, error) {
				return catalog.KeyValid, tc.change(ctx, svc, orgID, actor, id)
			}
			if err := svc.VerifyProviderKey(ctx, orgID, id, check); err != nil {
				t.Fatal(err)
			}
			keys, err := svc.ProviderKeys(ctx, orgID)
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if len(keys) != 0 {
					t.Fatalf("deleted key came back: %+v", keys)
				}
				return
			}
			if len(keys) != 1 || keys[0].State != tc.want || keys[0].VerifiedAt != nil {
				t.Fatalf("got %+v, want state %s and no verified_at", keys, tc.want)
			}
		})
	}
}

func TestVerifyProviderKeyChecksOnlyUnverifiedKeysOfThisOrg(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	other, otherOrg := tests.VerifiedUser(t, client)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	svc := tests.Accounts(t)
	id := putProviderKey(t, ctx, svc, orgID, actor, providerA, []byte(checkedKey))
	otherID := putProviderKey(t, ctx, svc, otherOrg, accounts.Actor{UserID: other.ID, Role: accounts.RoleOwner}, providerA, []byte(checkedKey))

	var calls []string
	check := answer(catalog.KeyValid, nil, &calls)
	// Another org's key ID, a missing ID, and a disabled key are all left alone.
	for _, keyID := range []int64{otherID, otherID + id + 1000} {
		if err := svc.VerifyProviderKey(ctx, orgID, keyID, check); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.DisableProviderKey(ctx, orgID, actor, id); err != nil {
		t.Fatal(err)
	}
	if err := svc.VerifyProviderKey(ctx, orgID, id, check); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 0 {
		t.Fatalf("checked %v", calls)
	}
	if got := onlyProviderKey(t, ctx, svc, otherOrg).State; got != accounts.ProviderKeyUnverified {
		t.Fatalf("other org's key is %s", got)
	}
}

func TestVerifyProviderKeyReturnsCallErrors(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	svc := tests.Accounts(t)
	id := putProviderKey(t, ctx, svc, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, providerA, []byte(checkedKey))

	down := errors.New("provider unreachable")
	var calls []string
	if err := svc.VerifyProviderKey(ctx, orgID, id, answer(catalog.KeyUnknown, down, &calls)); !errors.Is(err, down) {
		t.Fatalf("got %v, want the call error so the job retries", err)
	}
	if got := onlyProviderKey(t, ctx, svc, orgID).State; got != accounts.ProviderKeyUnverified {
		t.Fatalf("state %s after a failed call", got)
	}
}
