package tests

import (
	"context"
	"encoding/base64"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/internal/accounts"
	"app/internal/billing"
	"app/internal/relay"
	"app/models"
	"app/services"
)

// Accounts returns the accounts service configured with the test keys.
func Accounts(t testing.TB) *accounts.Service {
	t.Helper()

	secret, err := base64.StdEncoding.DecodeString(apiKeySecret)
	if err != nil {
		t.Fatal(err)
	}
	providerKeys, err := accounts.ParseKeyring(testProviderKeys)
	if err != nil {
		t.Fatal(err)
	}
	svc, err := accounts.New(secret, providerKeys, func(id string) bool {
		return id == "test-provider-a" || id == "test-provider-b"
	})
	if err != nil {
		t.Fatal(err)
	}

	return svc
}

// Billing returns the billing service on the test accounts service.
func Billing(t testing.TB) *billing.Service {
	t.Helper()

	return billing.New(Accounts(t))
}

// RelayBudgets returns the relay's budgets port on real budgets.
func RelayBudgets(t testing.TB) relay.Budgets {
	t.Helper()

	return services.RelayBudgets(Billing(t))
}

// InOrg sets app.org_id for the rest of this test's transaction, so later
// queries see that org's rows. Row-level security hides them otherwise.
func InOrg(t testing.TB, ctx context.Context, orgID int64) {
	t.Helper()

	if _, err := db.SelectOne[string](ctx, "select set_config('app.org_id', ?, true)", strconv.FormatInt(orgID, 10)); err != nil {
		t.Fatal(err)
	}
}

// VerifiedUser creates a verified user and a personal org named after them.
func VerifiedUser(t testing.TB, client *laraveltest.Client) (models.User, int64) {
	t.Helper()

	user := client.Create(factories.User)
	orgID, err := Accounts(t).CreateOrg(client.Context(), user.ID, user.Name)
	if err != nil {
		t.Fatal(err)
	}

	return user, orgID
}
