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
	client.Get("/activity").AssertOK().AssertInertia("Activity").AssertProp("calls", nil).
		AssertPropCount("groups", 2).AssertProp("groups.0.provider_name", "Exa").AssertProp("groups.1.provider_name", "Hunter").
		AssertProp("groups.0.calls.0.id", latest).AssertProp("groups.0.calls.0.key_name", "Crawler").
		AssertProp("groups.0.calls.0.counted_micro", 70).AssertProp("groups.0.calls.0.succeeded", true).
		AssertPropCount("groups.0.calls", 1).AssertProp("groups.0.totals.0.calls", 1).AssertProp("groups.0.totals.0.failed", 0).
		AssertProp("groups.1.calls.0.id", failed).AssertProp("groups.1.totals.0.failed", 1).AssertProp("groups.1.totals.0.counted_micro", 70).
		AssertProp("totals.0.calls", 2).AssertProp("totals.0.failed", 1).AssertProp("totals.0.counted_micro", 140).
		AssertProp("filters.range", "7d").AssertProp("call", nil).AssertPropCount("keys", 1).
		AssertDontSee("Secret project")
	client.Get("/activity?range=24h").AssertPropCount("groups", 1).AssertProp("groups.0.provider_id", "exa")
	client.Get("/activity?failed=true").AssertPropCount("groups", 1).AssertProp("groups.0.calls.0.id", failed)
	client.Get(fmt.Sprintf("/activity?key=%d", keyID)).AssertPropCount("groups", 2).AssertProp("filters.key", keyID)
	// One provider lists all its calls.
	client.Get("/activity?provider=exa").AssertPropCount("calls.data", 1).AssertProp("calls.data.0.id", latest).
		AssertPropCount("groups", 0).AssertProp("provider", "Exa").AssertProp("totals.0.calls", 1)
	// A tool that left the catalog keeps its ID as a name.
	client.Get("/activity?range=30d").AssertPropCount("groups", 3).
		AssertProp("groups.2.provider_name", "gone").AssertProp("groups.2.calls.0.tool_name", "old_tool")
	client.Get("/activity?range=30d&provider=gone").AssertPropCount("calls.data", 1).AssertProp("provider", "gone")
	// Filters that don't fit are ignored, and so is another workspace's key.
	client.Get(fmt.Sprintf("/activity?range=9y&failed=maybe&provider=%%00&key=%d&cursor=broken&call=x", otherKey)).AssertOK().
		AssertPropCount("groups", 2).AssertProp("filters.key", 0).AssertProp("filters.provider", "").AssertProp("filters.range", "7d")

	// A call opens whatever the filters are.
	client.Get(fmt.Sprintf("/activity?range=24h&call=%d", old)).AssertProp("call.id", old).AssertProp("call.tool_url", "").
		AssertProp("call.price_lines.0.amount_micro", 70).AssertPropCount("groups", 1)
	client.Get(fmt.Sprintf("/activity?call=%d", latest)).AssertProp("call.tool_url", "/tools/exa/search")
	client.Get(fmt.Sprintf("/activity?call=%d", foreign)).AssertOK().AssertProp("call", nil).AssertProp("filters.call", foreign)

	// A busy provider shows its five latest calls, and its page has the rest.
	for range 6 {
		latest = recordCall(t, ctx, orgID, keyID, "exa", "search", 200, now)
	}
	client.Get("/activity").AssertPropCount("groups", 2).AssertPropCount("groups.0.calls", 5).
		AssertProp("groups.0.calls.0.id", latest).AssertProp("groups.0.totals.0.calls", 7).AssertPropCount("groups.1.calls", 1)
	client.Get("/activity?provider=exa").AssertPropCount("calls.data", 7)
}
