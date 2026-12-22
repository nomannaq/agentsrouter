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

const connectionFixture = "fixture-provider-token-000000001234"

func seedConnection(t *testing.T, client *laraveltest.Client, orgID, userID int64, provider string) int64 {
	t.Helper()
	id, err := tests.Accounts(t).PutProviderKey(client.Context(), orgID,
		accounts.Actor{UserID: userID, Role: accounts.RoleOwner}, provider, []byte(connectionFixture))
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
		if p.OwnKeyAllowed() {
			n++
		}
	}

	return n
}

func TestConnectionsShowOnlyCurrentOrgMetadata(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	other, otherOrg := tests.VerifiedUser(t, client)
	id := seedConnection(t, client, orgID, owner.ID, "test-provider-a")
	seedConnection(t, client, otherOrg, other.ID, "test-provider-b")

	response := client.ActingAs(&owner).Get("/connections").
		AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertDontSee(connectionFixture).
		AssertDontSee("test-provider-b").
		AssertInertia("Connections").
		AssertProp("can_manage", true).
		AssertPropCount("providers", approvedForOwnKeys(t)).
		AssertPropCount("connections", 1).
		AssertProp("connections.0.id", id).
		AssertProp("connections.0.provider_id", "test-provider-a").
		AssertProp("connections.0.provider_name", "test-provider-a").
		AssertProp("connections.0.hint", "…1234").
		AssertProp("connections.0.state", "unverified").
		AssertPropMissing("connections.0.key").
		AssertPropMissing("connections.0.kid").
		AssertPropMissing("connections.0.ciphertext").
		AssertPropMissing("connections.0.credential_revision")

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

func TestConnectionsAreReadOnlyForMembers(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	id := seedConnection(t, client, orgID, owner.ID, "test-provider-a")
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	client = client.ActingAs(&member)

	client.Get("/connections").AssertOK().AssertInertia("Connections").
		AssertProp("can_manage", false).AssertProp("connections.0.id", id)

	path := fmt.Sprintf("/connections/%d", id)
	client.Post("/connections", nil).AssertForbidden().AssertHeader("Cache-Control", "no-store")
	client.Patch(path, nil).AssertForbidden().AssertHeader("Cache-Control", "no-store")
	client.Delete(path).AssertForbidden().AssertHeader("Cache-Control", "no-store")
}

func TestConnectionStoreRejectsAnUnapprovedProvider(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	client = client.ActingAs(&owner).From("/connections").WithoutRedirects()

	client.Post("/connections", url.Values{"provider_id": {"theirstack"}, "key": {connectionFixture}}).
		AssertRedirectBack().
		AssertHeader("Cache-Control", "no-store").
		AssertInvalidMessage("provider_id", "This provider doesn't accept your own key yet.").
		AssertSessionMissingInput("key")
	client.Get("/connections").AssertInertia("Connections").AssertPropCount("connections", 0)
}

func TestConnectionStoreDoesNotRetainRejectedKeys(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	services.From(client.Context()).Accounts = tests.Accounts(t)
	client = client.ActingAs(&owner).From("/connections").WithoutRedirects()

	for _, sample := range []struct {
		key     string
		message string
	}{
		{key: " " + connectionFixture, message: "Paste the key exactly as the provider shows it, without spaces."},
		{key: strings.Repeat("x", 4097)},
	} {
		res := client.Post("/connections", url.Values{"provider_id": {"test-provider-a"}, "key": {sample.key}}).
			AssertRedirectBack().
			AssertHeader("Cache-Control", "no-store").
			AssertInvalid("key").
			AssertDontSee(strings.TrimSpace(sample.key)).
			AssertSessionHasInput("provider_id", "test-provider-a").
			AssertSessionMissingInput("key")
		if sample.message != "" {
			res.AssertInvalidMessage("key", sample.message)
		}
		client.Get("/connections").AssertDontSee(strings.TrimSpace(sample.key)).
			AssertInertia("Connections").AssertPropCount("connections", 0)
	}
}

func TestConnectionStoreRejectsMalformedBasicKey(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	client = client.ActingAs(&owner).From("/connections").WithoutRedirects()
	provider, ok := services.From(client.Context()).Catalog.Provider("twilio")
	if !ok || provider.KeyHint == "" {
		t.Fatal("Twilio key-entry hint is missing")
	}

	client.Post("/connections", url.Values{"provider_id": {"twilio"}, "key": {connectionFixture}}).
		AssertRedirectBack().
		AssertInvalidMessage("key", provider.KeyHint).
		AssertSessionMissingInput("key").
		AssertDontSee(connectionFixture)
	client.Get("/connections").AssertInertia("Connections").AssertPropCount("connections", 0)
}

func TestConnectionStoreSavesAKeyForAnApprovedProvider(t *testing.T) {
	client := tests.New(t)
	_, orgID := tests.VerifiedUser(t, client)
	admin := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, admin.ID, accounts.RoleAdmin)
	svc := tests.Accounts(t)
	services.From(client.Context()).Accounts = svc
	client = client.ActingAs(&admin).From("/connections").WithoutRedirects()

	client.Post("/connections", url.Values{"provider_id": {"test-provider-a"}, "key": {connectionFixture}}).
		AssertRedirectToRoute("connections").
		AssertHeader("Cache-Control", "no-store").
		AssertDontSee(connectionFixture).
		AssertSessionMissingInput("key")
	client.Get("/connections").AssertDontSee(connectionFixture).AssertInertia("Connections").
		AssertFlash("status", "Key saved.").
		AssertPropCount("connections", 1).
		AssertProp("connections.0.state", "unverified")

	credential, err := svc.ProviderKeyForCall(client.Context(), orgID, "test-provider-a")
	if err != nil {
		t.Fatal(err)
	}
	if string(credential.Secret) != connectionFixture {
		t.Fatal("stored connection does not open to the submitted key")
	}
}

func TestConnectionsCanBeDisabledEnabledAndDeleted(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	id := seedConnection(t, client, orgID, owner.ID, "test-provider-a")
	client = client.ActingAs(&owner).From("/connections").WithoutRedirects()
	path := fmt.Sprintf("/connections/%d", id)

	client.Patch(path, nil).AssertInvalid("enabled").AssertHeader("Cache-Control", "no-store")

	client.Patch(path, url.Values{"enabled": {"false"}}).
		AssertRedirectToRoute("connections").AssertHeader("Cache-Control", "no-store")
	client.Get("/connections").AssertInertia("Connections").
		AssertFlash("status", "Connection disabled.").AssertProp("connections.0.state", "disabled")

	client.Patch(path, url.Values{"enabled": {"true"}}).
		AssertRedirectToRoute("connections").AssertHeader("Cache-Control", "no-store")
	client.Get("/connections").AssertInertia("Connections").
		AssertFlash("status", "Connection enabled.").AssertProp("connections.0.state", "unverified")

	client.Delete(path).AssertRedirectToRoute("connections").AssertHeader("Cache-Control", "no-store")
	client.Get("/connections").AssertInertia("Connections").
		AssertFlash("status", "Connection deleted.").AssertPropCount("connections", 0)
}

func TestConnectionsCannotChangeAnotherOrgsKey(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	other, otherOrg := tests.VerifiedUser(t, client)
	id := seedConnection(t, client, otherOrg, other.ID, "test-provider-a")
	path := fmt.Sprintf("/connections/%d", id)
	client = client.ActingAs(&owner)

	client.Patch(path, url.Values{"enabled": {"false"}}).AssertNotFound().AssertHeader("Cache-Control", "no-store")
	client.Delete(path).AssertNotFound().AssertHeader("Cache-Control", "no-store")
}

func TestSavingOrEnablingAKeyQueuesItsCheck(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	owner, orgID := tests.VerifiedUser(t, client)
	services.From(client.Context()).Accounts = tests.Accounts(t)
	client = client.ActingAs(&owner).From("/connections").WithoutRedirects()

	client.Post("/connections", url.Values{"provider_id": {"test-provider-a"}, "key": {connectionFixture}}).
		AssertRedirectToRoute("connections")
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

	path := fmt.Sprintf("/connections/%d", id)
	client.Patch(path, url.Values{"enabled": {"false"}}).AssertRedirectToRoute("connections")
	queued.AssertPushedTimes[jobs.VerifyProviderKey](1)
	client.Patch(path, url.Values{"enabled": {"true"}}).AssertRedirectToRoute("connections")
	queued.AssertPushedTimes[jobs.VerifyProviderKey](2)

	// A refused save queues nothing.
	client.Post("/connections", url.Values{"provider_id": {"theirstack"}, "key": {connectionFixture}})
	queued.AssertPushedTimes[jobs.VerifyProviderKey](2)
}

func TestConnectionsShowAKeyBeingChecked(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	svc := services.From(client.Context()).Accounts
	// Saved through the domain, so nothing is queued and no provider is called.
	for _, provider := range []string{"hunter", "keenable"} {
		if _, err := svc.PutProviderKey(client.Context(), orgID, actor, provider, []byte(connectionFixture)); err != nil {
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
	client.Get("/connections").AssertProp("connections.0.provider_id", "hunter").
		AssertProp("connections.0.checking", true).AssertProp("connections.1.checking", false)
	// Past the window, an unanswered check stops the page polling.
	client.Travel(checkWindowForTest).Get("/connections").AssertProp("connections.0.checking", false)
}

const checkWindowForTest = 2*time.Minute + time.Second

func TestVerifyProviderKeyJobRunsTheCheck(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	id := seedConnection(t, client, orgID, owner.ID, "test-provider-a")
	svc := services.From(client.Context())
	svc.Accounts = tests.Accounts(t)
	// test-provider-a has no key check, so the real relay answers unknown without calling anyone.
	svc.Relay = relay.New(nil, nil, nil, 1)

	client.Attempt(jobs.VerifyProviderKey{OrgID: orgID, ProviderKeyID: id}).AssertSucceeded()
	client.Attempt(jobs.VerifyProviderKey{OrgID: orgID, ProviderKeyID: id + 1000}).AssertSucceeded()
	client.ActingAs(&owner).Get("/connections").AssertProp("connections.0.state", "unverified")
}

// The page tells a key that worked before from one that was never tried.
func TestAReenabledKeyRemembersThatItWorked(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	id := seedConnection(t, client, orgID, owner.ID, "test-provider-a")
	svc := tests.Accounts(t)
	client = client.ActingAs(&owner)
	verified := func() bool {
		t.Helper()
		row := client.Get("/connections").AssertProp("connections.0.state", "unverified").Prop[[]map[string]any]("connections")[0]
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
	path := fmt.Sprintf("/connections/%d", id)
	for _, enabled := range []string{"false", "true"} {
		client.WithoutRedirects().Patch(path, url.Values{"enabled": {enabled}}).AssertRedirectToRoute("connections")
	}
	if !verified() {
		t.Error("the key no longer counts as having worked")
	}
}
