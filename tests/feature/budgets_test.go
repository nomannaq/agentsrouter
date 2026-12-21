package feature_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.laravel.com/config"

	"app/internal/money"
	"app/routes"
	"app/services"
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
