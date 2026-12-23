package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/internal/relay"
	"app/jobs"
	"app/services"
	"app/tests"
)

const providerKeyFixture = "fixture-provider-token-000000001234"

func seedProviderKey(t *testing.T, client *laraveltest.Client, orgID, userID int64, provider string) int64 {
	t.Helper()
	id, err := tests.Accounts(t).PutProviderKey(client.Context(), orgID,
		accounts.Actor{UserID: userID, Role: accounts.RoleOwner}, provider, []byte(providerKeyFixture))
	if err != nil {
		t.Fatal(err)
	}

	return id
}

// approvedForOwnKeys counts the real catalog's providers that accept customers' own keys.
func approvedForOwnKeys(t *testing.T) int {
	t.Helper()
	tools, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, p := range tools.Providers() {
		if p.OwnKeyAllowed() && !p.UsesAccount() {
			n++
		}
	}

	return n
}

func TestProviderKeysShowOnlyCurrentOrgMetadata(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	other, otherOrg := tests.VerifiedUser(t, client)
	id := seedProviderKey(t, client, orgID, owner.ID, "test-provider-a")
	seedProviderKey(t, client, otherOrg, other.ID, "test-provider-b")

	response := client.ActingAs(&owner).Get("/tools/providers").
		AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertDontSee(providerKeyFixture).
		AssertDontSee("test-provider-b").
		AssertInertia("Providers").
		AssertProp("can_manage", true).
		AssertPropCount("providers", approvedForOwnKeys(t)).
		AssertPropCount("keys", 1).
		AssertProp("keys.0.id", id).
		AssertProp("keys.0.provider_id", "test-provider-a").
		AssertProp("keys.0.provider_name", "test-provider-a").
		AssertProp("keys.0.hint", "…1234").
		AssertProp("keys.0.state", "unverified").
		AssertPropMissing("keys.0.key").
		AssertPropMissing("keys.0.kid").
		AssertPropMissing("keys.0.ciphertext").
		AssertPropMissing("keys.0.credential_revision")

	for i, provider := range response.Prop[[]map[string]any]("providers") {
		if provider["id"] == "hunter" {
			response.AssertProp(fmt.Sprintf("providers.%d", i), map[string]any{
				"id":          "hunter",
				"name":        "Hunter",
				"homepage":    "https://hunter.io",
				"data_region": "eu",
				"tool_count":  3,
				"categories": []any{
					map[string]any{"value": "email-verification", "label": "Email verification"},
					map[string]any{"value": "people", "label": "People & contacts"},
				},
			})
			return
		}
	}
	t.Fatal("Hunter missing from the list of providers")
}

func TestProviderKeysAreReadOnlyForMembers(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	id := seedProviderKey(t, client, orgID, owner.ID, "test-provider-a")
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	client = client.ActingAs(&member)

	client.Get("/tools/providers").AssertOK().AssertInertia("Providers").
		AssertProp("can_manage", false).AssertProp("keys.0.id", id)

	path := fmt.Sprintf("/tools/providers/%d", id)
	client.Post("/tools/providers", nil).AssertForbidden().AssertHeader("Cache-Control", "no-store")
	client.Patch(path, nil).AssertForbidden().AssertHeader("Cache-Control", "no-store")
	client.Delete(path).AssertForbidden().AssertHeader("Cache-Control", "no-store")
}

func TestProviderKeyStoreRejectsAnUnapprovedProvider(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	client = client.ActingAs(&owner).From("/tools/providers").WithoutRedirects()

	client.Post("/tools/providers", url.Values{"provider_id": {"theirstack"}, "key": {providerKeyFixture}}).
		AssertRedirectBack().
		AssertHeader("Cache-Control", "no-store").
		AssertInvalidMessage("provider_id", "This provider doesn't accept your own key yet.").
		AssertSessionMissingInput("key")
	client.Get("/tools/providers").AssertInertia("Providers").AssertPropCount("keys", 0)
}

func TestProviderKeyStoreDoesNotRetainRejectedKeys(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	services.From(client.Context()).Accounts = tests.Accounts(t)
	client = client.ActingAs(&owner).From("/tools/providers").WithoutRedirects()

	for _, sample := range []struct {
		key     string
		message string
	}{
		{key: " " + providerKeyFixture, message: "Paste the key exactly as the provider shows it, without spaces."},
		{key: strings.Repeat("x", 4097)},
	} {
		res := client.Post("/tools/providers", url.Values{"provider_id": {"test-provider-a"}, "key": {sample.key}}).
			AssertRedirectBack().
			AssertHeader("Cache-Control", "no-store").
			AssertInvalid("key").
			AssertDontSee(strings.TrimSpace(sample.key)).
			AssertSessionHasInput("provider_id", "test-provider-a").
			AssertSessionMissingInput("key")
		if sample.message != "" {
			res.AssertInvalidMessage("key", sample.message)
		}
		client.Get("/tools/providers").AssertDontSee(strings.TrimSpace(sample.key)).
			AssertInertia("Providers").AssertPropCount("keys", 0)
	}
}

func TestProviderKeyStoreRejectsMalformedBasicKey(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	client = client.ActingAs(&owner).From("/tools/providers").WithoutRedirects()
	provider, ok := services.From(client.Context()).Catalog.Provider("twilio")
	if !ok || provider.KeyHint == "" {
		t.Fatal("Twilio key-entry hint is missing")
	}

	client.Post("/tools/providers", url.Values{"provider_id": {"twilio"}, "key": {providerKeyFixture}}).
		AssertRedirectBack().
		AssertInvalidMessage("key", provider.KeyHint).
		AssertSessionMissingInput("key").
		AssertDontSee(providerKeyFixture)
	client.Get("/tools/providers").AssertInertia("Providers").AssertPropCount("keys", 0)
}

func TestProviderKeyStoreSavesAKeyForAnApprovedProvider(t *testing.T) {
	client := tests.New(t)
	_, orgID := tests.VerifiedUser(t, client)
	admin := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, admin.ID, accounts.RoleAdmin)
	svc := tests.Accounts(t)
	services.From(client.Context()).Accounts = svc
	client = client.ActingAs(&admin).From("/tools/providers").WithoutRedirects()

	client.Post("/tools/providers", url.Values{"provider_id": {"test-provider-a"}, "key": {providerKeyFixture}}).
		AssertRedirectToRoute("providers").
		AssertHeader("Cache-Control", "no-store").
		AssertDontSee(providerKeyFixture).
		AssertSessionMissingInput("key")
	client.Get("/tools/providers").AssertDontSee(providerKeyFixture).AssertInertia("Providers").
		AssertFlash("status", "Key saved.").
		AssertPropCount("keys", 1).
		AssertProp("keys.0.state", "unverified")

	credential, err := svc.ProviderKeyForCall(client.Context(), orgID, "test-provider-a")
	if err != nil {
		t.Fatal(err)
	}
	if string(credential.Secret) != providerKeyFixture {
		t.Fatal("stored key does not open to the submitted key")
	}
}

func TestProviderKeysCanBeDisabledEnabledAndDeleted(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	id := seedProviderKey(t, client, orgID, owner.ID, "test-provider-a")
	client = client.ActingAs(&owner).From("/tools/providers").WithoutRedirects()
	path := fmt.Sprintf("/tools/providers/%d", id)

	client.Patch(path, nil).AssertInvalid("enabled").AssertHeader("Cache-Control", "no-store")

	client.Patch(path, url.Values{"enabled": {"false"}}).
		AssertRedirectToRoute("providers").AssertHeader("Cache-Control", "no-store")
	client.Get("/tools/providers").AssertInertia("Providers").
		AssertFlash("status", "Key disabled.").AssertProp("keys.0.state", "disabled")

	client.Patch(path, url.Values{"enabled": {"true"}}).
		AssertRedirectToRoute("providers").AssertHeader("Cache-Control", "no-store")
	client.Get("/tools/providers").AssertInertia("Providers").
		AssertFlash("status", "Key enabled.").AssertProp("keys.0.state", "unverified")

	client.Delete(path).AssertRedirectToRoute("providers").AssertHeader("Cache-Control", "no-store")
	client.Get("/tools/providers").AssertInertia("Providers").
		AssertFlash("status", "Key deleted.").AssertPropCount("keys", 0)
}

func TestProviderKeysCannotChangeAnotherOrgsKey(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	other, otherOrg := tests.VerifiedUser(t, client)
	id := seedProviderKey(t, client, otherOrg, other.ID, "test-provider-a")
	path := fmt.Sprintf("/tools/providers/%d", id)
	client = client.ActingAs(&owner)

	client.Patch(path, url.Values{"enabled": {"false"}}).AssertNotFound().AssertHeader("Cache-Control", "no-store")
	client.Delete(path).AssertNotFound().AssertHeader("Cache-Control", "no-store")
}

func TestSavingOrEnablingAKeyQueuesItsCheck(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	owner, orgID := tests.VerifiedUser(t, client)
	services.From(client.Context()).Accounts = tests.Accounts(t)
	client = client.ActingAs(&owner).From("/tools/providers").WithoutRedirects()

	client.Post("/tools/providers", url.Values{"provider_id": {"test-provider-a"}, "key": {providerKeyFixture}}).
		AssertRedirectToRoute("providers")
	keys, err := tests.Accounts(t).ProviderKeys(client.Context(), orgID)
	if err != nil || len(keys) != 1 {
		t.Fatalf("keys %v, %v", keys, err)
	}
	id := keys[0].ID
	for _, job := range queued.Pushed[jobs.VerifyProviderKey]() {
		if job.Job != (jobs.VerifyProviderKey{OrgID: orgID, ProviderKeyID: id}) {
			t.Fatalf("queued %+v for key %d in org %d", job.Job, id, orgID)
		}
	}
	queued.AssertPushedTimes[jobs.VerifyProviderKey](1)

	path := fmt.Sprintf("/tools/providers/%d", id)
	client.Patch(path, url.Values{"enabled": {"false"}}).AssertRedirectToRoute("providers")
	queued.AssertPushedTimes[jobs.VerifyProviderKey](1)
	client.Patch(path, url.Values{"enabled": {"true"}}).AssertRedirectToRoute("providers")
	queued.AssertPushedTimes[jobs.VerifyProviderKey](2)

	// A refused save queues nothing.
	client.Post("/tools/providers", url.Values{"provider_id": {"theirstack"}, "key": {providerKeyFixture}})
	queued.AssertPushedTimes[jobs.VerifyProviderKey](2)
}

func TestProvidersShowAKeyBeingChecked(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	svc := services.From(client.Context()).Accounts
	// Saved through the domain, so nothing is queued and no provider is called.
	for _, provider := range []string{"hunter", "keenable"} {
		if _, err := svc.PutProviderKey(client.Context(), orgID, actor, provider, []byte(providerKeyFixture)); err != nil {
			t.Fatal(err)
		}
	}
	keys, err := svc.ProviderKeys(client.Context(), orgID)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.DisableProviderKey(client.Context(), orgID, actor, keys[1].ID); err != nil {
		t.Fatal(err)
	}
	client = client.ActingAs(&owner)

	// Hunter has a key check and its key is new; Keenable's key is disabled.
	client.Get("/tools/providers").AssertProp("keys.0.provider_id", "hunter").
		AssertProp("keys.0.checking", true).AssertProp("keys.1.checking", false)
	// Past the window, an unanswered check stops the page polling.
	client.Travel(checkWindowForTest).Get("/tools/providers").AssertProp("keys.0.checking", false)
}

const checkWindowForTest = 2*time.Minute + time.Second

func TestVerifyProviderKeyJobRunsTheCheck(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	id := seedProviderKey(t, client, orgID, owner.ID, "test-provider-a")
	svc := services.From(client.Context())
	svc.Accounts = tests.Accounts(t)
	// test-provider-a has no key check, so the real relay answers unknown without calling anyone.
	svc.Relay = relay.New(nil, nil, nil, 1)

	client.Attempt(jobs.VerifyProviderKey{OrgID: orgID, ProviderKeyID: id}).AssertSucceeded()
	client.Attempt(jobs.VerifyProviderKey{OrgID: orgID, ProviderKeyID: id + 1000}).AssertSucceeded()
	client.ActingAs(&owner).Get("/tools/providers").AssertProp("keys.0.state", "unverified")
}

// The page tells a key that worked before from one that was never tried.
func TestAReenabledKeyRemembersThatItWorked(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	id := seedProviderKey(t, client, orgID, owner.ID, "test-provider-a")
	svc := tests.Accounts(t)
	client = client.ActingAs(&owner)
	verified := func() bool {
		t.Helper()
		row := client.Get("/tools/providers").AssertProp("keys.0.state", "unverified").Prop[[]map[string]any]("keys")[0]
		return row["verified_at"] != nil
	}
	if verified() {
		t.Error("a new key counts as having worked")
	}

	keys, err := svc.ProviderKeys(client.Context(), orgID)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RecordProviderKeyUse(client.Context(), orgID, id, keys[0].CredentialRevision, catalog.KeyValid); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/tools/providers/%d", id)
	for _, enabled := range []string{"false", "true"} {
		client.WithoutRedirects().Patch(path, url.Values{"enabled": {enabled}}).AssertRedirectToRoute("providers")
	}
	if !verified() {
		t.Error("the key no longer counts as having worked")
	}
}
