package accounts_test

import (
	"errors"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/internal/accounts"
	"app/tests"
)

func TestRequestProviderStoresActorAndIsolatesOrgs(t *testing.T) {
	client := tests.New(t)
	user, orgID := tests.VerifiedUser(t, client)
	_, otherOrgID := tests.VerifiedUser(t, client)
	ctx := client.Context()
	actor := accounts.Actor{UserID: user.ID, Role: accounts.RoleOwner}
	name := strings.Repeat("界", 100)

	if err := tests.Accounts(t).RequestProvider(ctx, orgID, actor, name, "Research"); err != nil {
		t.Fatal(err)
	}

	tests.InOrg(t, ctx, orgID)
	client.AssertDatabaseHas("provider_requests", db.Values{
		"org_id": orgID, "user_id": user.ID, "provider_name": name, "use_case": "Research",
	})
	tests.InOrg(t, ctx, otherOrgID)
	client.AssertDatabaseEmpty("provider_requests")
}

func TestRequestProviderRejectsInvalidLengths(t *testing.T) {
	svc := tests.Accounts(t)
	actor := accounts.Actor{Role: accounts.RoleMember}
	for _, tc := range []struct {
		name         string
		providerName string
		useCase      string
	}{
		{name: "empty name"},
		{name: "long name", providerName: strings.Repeat("界", 101)},
		{name: "long use case", providerName: "Example", useCase: strings.Repeat("界", 1001)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := svc.RequestProvider(t.Context(), 0, actor, tc.providerName, tc.useCase)
			if !errors.Is(err, accounts.ErrInvalidProviderRequest) {
				t.Fatalf("got %v, want %v", err, accounts.ErrInvalidProviderRequest)
			}
		})
	}
}
