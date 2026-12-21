package accounts_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.laravel.com/db"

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

func TestRecordProviderKeyUseStates(t *testing.T) {
	const (
		unverified = accounts.ProviderKeyUnverified
		active     = accounts.ProviderKeyActive
		invalid    = accounts.ProviderKeyInvalid
		disabled   = accounts.ProviderKeyDisabled
	)
	for _, row := range []struct {
		from, valid, rejected, unknown accounts.ProviderKeyState
	}{
		{unverified, active, invalid, unverified},
		{active, active, invalid, active},
		{invalid, invalid, invalid, invalid},
		{disabled, disabled, disabled, disabled},
	} {
		for _, tc := range []struct {
			status catalog.KeyStatus
			want   accounts.ProviderKeyState
		}{{catalog.KeyValid, row.valid}, {catalog.KeyRejected, row.rejected}, {catalog.KeyUnknown, row.unknown}} {
			t.Run(string(row.from)+"/"+string(tc.status), func(t *testing.T) {
				client := tests.New(t)
				ctx := client.Context()
				owner, org := tests.VerifiedUser(t, client)
				svc := tests.Accounts(t)
				id := putProviderKey(t, ctx, svc, org, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, providerA, []byte(checkedKey))
				tests.InOrg(t, ctx, org)
				var verified *time.Time
				if row.from == active {
					verified = new(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
				}
				if _, err := db.Exec(ctx, "update provider_keys set state = ?, verified_at = ? where id = ?", row.from, verified, id); err != nil {
					t.Fatal(err)
				}
				revision := onlyProviderKey(t, ctx, svc, org).CredentialRevision
				if err := svc.RecordProviderKeyUse(ctx, org, id, revision, tc.status); err != nil {
					t.Fatal(err)
				}
				got := onlyProviderKey(t, ctx, svc, org)
				if got.State != tc.want || got.LastUsedAt == nil {
					t.Fatalf("state = %s, want %s, last_used_at = %v", got.State, tc.want, got.LastUsedAt)
				}
				if row.from == unverified && tc.want == active {
					verified = got.LastUsedAt
				}
				if (got.VerifiedAt == nil) != (verified == nil) || verified != nil && !verified.Equal(*got.VerifiedAt) {
					t.Errorf("verified_at = %v, want %v", got.VerifiedAt, verified)
				}
			})
		}
	}
}

func TestRecordProviderKeyUseScopeAndThrottle(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, org := tests.VerifiedUser(t, client)
	_, other := tests.VerifiedUser(t, client)
	svc := tests.Accounts(t)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	id := putProviderKey(t, ctx, svc, org, actor, providerA, []byte(checkedKey))
	stale := onlyProviderKey(t, ctx, svc, org).CredentialRevision
	putProviderKey(t, ctx, svc, org, actor, providerA, []byte("replacement-test-key"))
	current := onlyProviderKey(t, ctx, svc, org).CredentialRevision
	for _, call := range []struct{ org, revision int64 }{{org, stale}, {other, current}} {
		if err := svc.RecordProviderKeyUse(ctx, call.org, id, call.revision, catalog.KeyValid); err != nil {
			t.Fatal(err)
		}
		got := onlyProviderKey(t, ctx, svc, org)
		if got.State != accounts.ProviderKeyUnverified || got.VerifiedAt != nil || got.LastUsedAt != nil {
			t.Fatalf("stale revision or other org changed key: %+v", got)
		}
	}
	if err := svc.RecordProviderKeyUse(ctx, org, id, current, catalog.KeyValid); err != nil {
		t.Fatal(err)
	}
	first := onlyProviderKey(t, ctx, svc, org)
	if first.LastUsedAt == nil || first.VerifiedAt == nil {
		t.Fatal("first use did not set timestamps")
	}
	client.Travel(30 * time.Second)
	if err := svc.RecordProviderKeyUse(ctx, org, id, current, catalog.KeyUnknown); err != nil {
		t.Fatal(err)
	}
	got := onlyProviderKey(t, ctx, svc, org)
	if got.LastUsedAt == nil || !first.LastUsedAt.Equal(*got.LastUsedAt) {
		t.Errorf("recent last_used_at changed from %v to %v", first.LastUsedAt, got.LastUsedAt)
	}
	client.Travel(2 * time.Minute)
	if err := svc.RecordProviderKeyUse(ctx, org, id, current, catalog.KeyValid); err != nil {
		t.Fatal(err)
	}
	got = onlyProviderKey(t, ctx, svc, org)
	if got.LastUsedAt == nil || !got.LastUsedAt.After(*first.LastUsedAt) {
		t.Errorf("old last_used_at did not advance: %v", got.LastUsedAt)
	}
	if got.VerifiedAt == nil || !first.VerifiedAt.Equal(*got.VerifiedAt) {
		t.Errorf("verified_at changed from %v to %v", first.VerifiedAt, got.VerifiedAt)
	}
}
