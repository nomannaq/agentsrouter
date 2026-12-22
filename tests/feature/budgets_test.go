package feature_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/config"

	"app/database/factories"
	"app/internal/accounts"
	"app/internal/money"
	"app/routes"
	"app/services"
	"app/tests"
)

func (f toolFixture) setLimit(t *testing.T, keyID int64, limit money.Micro) {
	t.Helper()
	ctx := f.client.Context()
	members, err := services.From(ctx).Accounts.Members(ctx, f.orgID)
	if err != nil {
		t.Fatal(err)
	}
	if err := services.From(ctx).Billing.SetBudget(ctx, f.orgID, members[0].UserID, keyID, money.USD, limit); err != nil {
		t.Fatal(err)
	}
}

func TestToolCallOverBudget(t *testing.T) {
	f := newToolFixture(t)
	f.client.TravelTo(time.Date(2027, 3, 31, 12, 0, 0, 0, time.UTC))
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "{}")
	}))
	defer upstream.Close()
	p := toolProvider()
	p.Tools[0].Pricing.Price[0].AmountMicro = 600_000
	f.useProvider(p, upstream, toolCredentials(f.credential))

	f.setLimit(t, f.apiKeyID, 1_000_000)
	f.assertCall(t, f.post(toolPath, "{}"), http.StatusOK)
	res := f.post(toolPath, "{}").AssertStatus(http.StatusPaymentRequired)
	res.AssertExactJSON(map[string]any{"error": map[string]string{
		"code":    "budget_exceeded",
		"message": "This call doesn't fit in this API key's monthly budget of 1.00 USD. It resets at 2027-04-01T00:00:00Z.",
	}})
	assertToolErrorHeaders(t, res, false)

	f.setLimit(t, 0, 700_000)
	f.setLimit(t, f.apiKeyID, 9_000_000)
	f.post(toolPath, "{}").AssertStatus(http.StatusPaymentRequired).AssertExactJSON(map[string]any{"error": map[string]string{
		"code":    "budget_exceeded",
		"message": "This call doesn't fit in the workspace's monthly budget of 0.70 USD. It resets at 2027-04-01T00:00:00Z.",
	}})

	// Only paid calls stop. An agent can still ask what is left.
	f.client.WithToken(f.token).GetJSON("/v1/key").AssertOK().AssertExactJSON(map[string]any{
		"key_id": f.apiKeyID, "org_id": f.orgID,
		"budgets": []map[string]any{
			{"scope": "workspace", "currency": "USD", "limit_micro": 700_000, "remaining_micro": 100_000, "resets_at": "2027-04-01T00:00:00Z"},
			{"scope": "key", "currency": "USD", "limit_micro": 9_000_000, "remaining_micro": 8_400_000, "resets_at": "2027-04-01T00:00:00Z"},
		},
	})

	f.client.TravelTo(time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC))
	f.assertCall(t, f.post(toolPath, "{}"), http.StatusOK)
}

func TestKeyWithoutBudgets(t *testing.T) {
	f := newToolFixture(t)
	f.client.WithToken(f.token).GetJSON("/v1/key").AssertOK().AssertExactJSON(map[string]any{
		"key_id": f.apiKeyID, "org_id": f.orgID, "budgets": []any{},
	})
}

// A deploy must not cut off a call that was already paid for.
func TestShutdownWaitsForToolCalls(t *testing.T) {
	f := newToolFixture(t)
	if got := config.From(f.client.Context()).Server.ShutdownTimeout; got <= routes.ToolCallTimeout {
		t.Errorf("shutdown timeout = %v, want more than a call's %v", got, routes.ToolCallTimeout)
	}
	for _, p := range services.From(f.client.Context()).Catalog.Providers() {
		for _, tool := range p.Tools {
			if tool.Timeout >= routes.ToolCallTimeout {
				t.Errorf("%s/%s may take %v, longer than its request", p.ID, tool.ID, tool.Timeout)
			}
		}
	}
}

func budgetForm(keyID int64, currency, limit string) url.Values {
	return url.Values{"api_key_id": {strconv.FormatInt(keyID, 10)}, "currency": {currency}, "limit": {limit}}
}

func TestAnAdminManagesBudgets(t *testing.T) {
	client := tests.New(t)
	_, orgID := tests.VerifiedUser(t, client)
	admin := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, admin.ID, accounts.RoleAdmin)
	_, keyID, err := tests.Accounts(t).CreateKey(client.Context(), orgID, admin.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&admin)

	as.Get("/billing").AssertOK().AssertInertia("Billing").
		AssertProp("can_manage", true).AssertPropCount("budgets", 0).AssertProp("keys.0.name", "ci")

	as.Post("/billing/budgets", budgetForm(0, "USD", "25.50")).AssertRedirect("/billing").AssertFlash("status", "Budget saved.")
	as.Post("/billing/budgets", budgetForm(keyID, "EUR", "10")).AssertRedirect("/billing")
	page := as.Get("/billing").AssertPropCount("budgets", 2).
		AssertProp("budgets.0.api_key_id", 0).AssertProp("budgets.0.currency", "USD").
		AssertProp("budgets.0.limit_micro", 25_500_000).AssertProp("budgets.0.remaining_micro", 25_500_000).
		AssertProp("budgets.0.spent_micro", 0).
		AssertProp("budgets.1.key_name", "ci").AssertProp("budgets.1.currency", "EUR").
		AssertProp("budgets.1.limit_micro", 10_000_000)

	id := strconv.FormatInt(page.Prop[int64]("budgets.1.id"), 10)
	as.Delete("/billing/budgets/"+id).AssertRedirect("/billing").AssertFlash("status", "Budget removed.")
	as.Delete("/billing/budgets/" + id).AssertNotFound()
	as.Get("/billing").AssertPropCount("budgets", 1)

	as.Get("/audit").AssertOK().
		AssertProp("events.0.action", "budget.removed").AssertProp("events.0.target_label", "ci").
		AssertProp("events.0.budget.old_limit_micro", 10_000_000).AssertProp("events.0.budget.new_limit_micro", nil).
		AssertProp("events.2.action", "budget.set").AssertProp("events.2.budget.api_key_id", 0).
		AssertProp("events.2.budget.currency", "USD").AssertProp("events.2.budget.new_limit_micro", 25_500_000)
}

func TestAMemberSeesBudgetsButCannotChangeThem(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	client.ActingAs(&owner).Post("/billing/budgets", budgetForm(0, "USD", "5")).AssertRedirect("/billing")

	as := client.ActingAs(&member)
	id := as.Get("/billing").AssertOK().AssertProp("can_manage", false).
		AssertProp("budgets.0.limit_micro", 5_000_000).Prop[int64]("budgets.0.id")
	as.Post("/billing/budgets", budgetForm(0, "USD", "500")).AssertForbidden()
	as.Delete("/billing/budgets/" + strconv.FormatInt(id, 10)).AssertForbidden()
	as.Get("/billing").AssertProp("budgets.0.limit_micro", 5_000_000)
}

func TestInvalidBudgetsAreRejected(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	other, otherOrg := tests.VerifiedUser(t, client)
	_, foreignKey, err := tests.Accounts(t).CreateKey(client.Context(), otherOrg, other.ID, "foreign", nil)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&other).Post("/billing/budgets", budgetForm(0, "USD", "7")).AssertRedirect("/billing")
	foreignBudget := client.ActingAs(&other).Get("/billing").Prop[int64]("budgets.0.id")

	as := client.ActingAs(&owner)
	for _, tc := range []struct {
		form  url.Values
		field string
	}{
		{budgetForm(0, "USD", ""), "limit"},
		{budgetForm(0, "USD", "0.001"), "limit"},
		{budgetForm(0, "USD", "-1"), "limit"},
		{budgetForm(0, "USD", "1e3"), "limit"},
		{budgetForm(0, "USD", "25,50"), "limit"},
		{budgetForm(0, "USD", "1000000.01"), "limit"},
		{url.Values{"currency": {"USD"}, "limit": {"1"}}, "api_key_id"},
		{budgetForm(0, "GBP", "1"), "currency"},
		{budgetForm(-1, "USD", "1"), "api_key_id"},
		{budgetForm(foreignKey, "USD", "1"), "api_key_id"},
	} {
		as.From("/billing").Post("/billing/budgets", tc.form).AssertRedirectBackWithErrors(tc.field)
	}
	as.Delete("/billing/budgets/" + strconv.FormatInt(foreignBudget, 10)).AssertNotFound()
	as.Get("/billing").AssertPropCount("budgets", 0)
}
