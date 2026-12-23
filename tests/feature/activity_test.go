package feature_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/database/factories"
	"app/internal/accounts"
	"app/tests"
)

func recordCall(t *testing.T, ctx context.Context, orgID, keyID int64, provider, tool string, status int, at time.Time) int64 {
	t.Helper()
	tests.InOrg(t, ctx, orgID)
	id, err := db.SelectOne[int64](ctx, `
		insert into calls (org_id, api_key_id, provider_id, tool_id, credential_source, outcome, provider_status, duration_ms,
			currency, price_lines, pricing_verified_at, max_charge_micro, actual_charge_micro, counted_micro, guard_action, created_at)
		values (?, ?, ?, ?, 'own', 'completed', ?, 12, 'USD', '[{"name":"call","amount_micro":70}]', '2026-12-21', 70, 70, 70, 'pass', ?)
		returning id`, orgID, keyID, provider, tool, status, at)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestActivityListsFiltersAndOpensCalls(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	other, otherOrg := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, ctx, orgID, member.ID, accounts.RoleMember)
	svc := tests.Accounts(t)
	_, keyID, err := svc.CreateKey(ctx, orgID, owner.ID, "Crawler", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, otherKey, err := svc.CreateKey(ctx, otherOrg, other.ID, "Secret project", nil)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	old := recordCall(t, ctx, orgID, keyID, "gone", "old_tool", 200, now.Add(-10*24*time.Hour))
	failed := recordCall(t, ctx, orgID, keyID, "hunter", "nothing", 404, now.Add(-48*time.Hour))
	latest := recordCall(t, ctx, orgID, keyID, "exa", "search", 200, now.Add(-time.Minute))
	foreign := recordCall(t, ctx, otherOrg, otherKey, "exa", "search", 200, now)

	// Members see it too.
	client = client.ActingAs(&member)
	client.Get("/activity").AssertOK().AssertInertia("Activity").
		AssertPropCount("calls.data", 2).AssertProp("calls.data.0.id", latest).AssertProp("calls.data.1.id", failed).
		AssertProp("calls.data.0.provider_name", "Exa").AssertProp("calls.data.0.key_name", "Crawler").
		AssertProp("calls.data.0.counted_micro", 70).AssertProp("calls.data.0.succeeded", true).
		AssertProp("totals.0.calls", 2).AssertProp("totals.0.failed", 1).AssertProp("totals.0.counted_micro", 140).
		AssertProp("filters.range", "7d").AssertProp("call", nil).AssertPropCount("keys", 1).
		AssertDontSee("Secret project")
	client.Get("/activity?range=24h").AssertPropCount("calls.data", 1)
	client.Get("/activity?failed=true").AssertPropCount("calls.data", 1).AssertProp("calls.data.0.id", failed)
	client.Get("/activity?provider=exa").AssertPropCount("calls.data", 1).AssertProp("calls.data.0.id", latest)
	client.Get(fmt.Sprintf("/activity?key=%d", keyID)).AssertPropCount("calls.data", 2).AssertProp("filters.key", keyID)
	// A tool that left the catalog keeps its ID as a name.
	client.Get("/activity?range=30d").AssertPropCount("calls.data", 3).
		AssertProp("calls.data.2.provider_name", "gone").AssertProp("calls.data.2.tool_name", "old_tool")
	// Filters that don't fit are ignored, and so is another workspace's key.
	client.Get(fmt.Sprintf("/activity?range=9y&failed=maybe&provider=nobody&key=%d&cursor=broken&call=x", otherKey)).AssertOK().
		AssertPropCount("calls.data", 2).AssertProp("filters.key", 0).AssertProp("filters.provider", "").AssertProp("filters.range", "7d")

	client.Get("/activity?provider=decodo").AssertPropCount("calls.data", 2).AssertProp("filters.provider", "") // in the catalog, but can't be called

	// A call opens whatever the filters are.
	client.Get(fmt.Sprintf("/activity?range=24h&call=%d", old)).AssertProp("call.id", old).AssertProp("call.tool_url", "").
		AssertProp("call.price_lines.0.amount_micro", 70).AssertPropCount("calls.data", 1)
	client.Get(fmt.Sprintf("/activity?call=%d", latest)).AssertProp("call.tool_url", "/tools/exa/search")
	client.Get(fmt.Sprintf("/activity?call=%d", foreign)).AssertOK().AssertProp("call", nil).AssertProp("filters.call", foreign)
}
