package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/accounts"
	"app/internal/billing"
	"app/internal/money"
	"app/services"
	"app/tests"
)

func TestHomeBeforeAndAfterTheFirstCall(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	other, otherOrg := tests.VerifiedUser(t, client)
	svc := tests.Accounts(t)
	_, keyID, err := svc.CreateKey(ctx, orgID, owner.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, otherKey, err := svc.CreateKey(ctx, otherOrg, other.ID, "Secret project", nil)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	recordCall(t, ctx, otherOrg, otherKey, "exa", "search", 200, now)
	as := client.NewBrowser().ActingAs(&owner)

	as.Get("/home").AssertInertia("Home").AssertPropCount("calls", 0).AssertPropCount("totals", 0).
		AssertPropCount("attention", 0).AssertProp("setup.2.done", false).
		AssertProp("prompts.0.provider.id", "exa").AssertProp("prompts.0.provider.connected", false).
		AssertDontSee("Secret project")

	// The numbers are this month's, and the list has the latest five of any month.
	recordCall(t, ctx, orgID, keyID, "exa", "search", 200, billing.MonthStart(now).Add(-time.Second))
	for range 4 {
		recordCall(t, ctx, orgID, keyID, "exa", "search", 200, now)
	}
	latest := recordCall(t, ctx, orgID, keyID, "exa", "search", 500, now)
	as.Get("/home").AssertPropCount("calls", 5).AssertProp("calls.0.id", latest).AssertProp("calls.0.key_name", "ci").
		AssertProp("totals.0.calls", 5).AssertProp("totals.0.failed", 1).AssertProp("totals.0.counted_micro", 350).
		AssertProp("setup.2.done", true).AssertDontSee("Secret project")

	member := join(t, client, orgID, accounts.RoleMember)
	client.NewBrowser().ActingAs(&member).Get("/home").AssertPropCount("calls", 5).AssertPropCount("setup", 0).
		AssertProp("can_connect", false).AssertProp("can_manage_providers", false)
}

func TestHomeWarns(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	member := join(t, client, orgID, accounts.RoleMember)
	svc := services.From(ctx)
	as := client.NewBrowser().ActingAs(&owner)

	// Someone tries a limited key from elsewhere, twice.
	secret, keyID, err := svc.Accounts.CreateKey(ctx, orgID, owner.ID, "ci", nil, accounts.OnlyFrom([]string{"203.0.113.7"}))
	if err != nil {
		t.Fatal(err)
	}
	client.WithIP("198.51.100.9").WithToken(secret).GetJSON("/v1/key").AssertForbidden()
	client.WithIP("192.0.2.1").WithToken(secret).GetJSON("/v1/key").AssertForbidden()
	as.Get("/home").AssertPropCount("attention", 1).AssertProp("attention.0.href", "/security").AssertSee("“ci” was used")

	// A provider rejects its key.
	id, err := svc.Accounts.PutProviderKey(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, "exa", []byte(providerKeyFixture))
	if err != nil {
		t.Fatal(err)
	}
	as.Get("/home").AssertPropCount("attention", 1).AssertProp("setup.0.done", true).AssertProp("prompts.0.provider.connected", true)
	tests.InOrg(t, ctx, orgID)
	if _, err := db.Exec(ctx, "update provider_keys set state = 'invalid' where id = ?", id); err != nil {
		t.Fatal(err)
	}
	as.Get("/home").AssertPropCount("attention", 2).AssertProp("attention.1.text", "Exa rejected the saved key, so calls to it fail.").
		AssertProp("setup.0.done", false)

	// A budget fills up: 79% is fine, 80% isn't.
	if err := svc.Billing.SetBudget(ctx, orgID, owner.ID, 0, money.USD, 1000); err != nil {
		t.Fatal(err)
	}
	reserve := func(amount money.Micro) {
		t.Helper()
		if _, err := svc.Billing.Reserve(ctx, billing.ReserveRequest{OrgID: orgID, APIKeyID: keyID, IdempotencyKey: fmt.Sprint(amount), Currency: money.USD, MaxCharge: amount}); err != nil {
			t.Fatal(err)
		}
	}
	reserve(799)
	as.Get("/home").AssertPropCount("attention", 2)
	reserve(1)
	as.Get("/home").AssertPropCount("attention", 3).
		AssertProp("attention.2.text", "The monthly USD budget of the workspace is 80% used.").AssertProp("attention.2.href", "/billing")

	// Members don't see addresses being tried, here or on Security.
	client.NewBrowser().ActingAs(&member).Get("/home").AssertPropCount("attention", 2).AssertDontSee("“ci” was used")

	// A week later the attempt is only on Security. A key that doesn't work doesn't matter at all.
	client.Travel(7*24*time.Hour + time.Minute)
	as.Get("/home").AssertDontSee("“ci” was used")
}
