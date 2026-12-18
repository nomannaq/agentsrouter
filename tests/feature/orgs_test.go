package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestTheDashboardUsesThePersonalOrg(t *testing.T) {
	client := tests.New(t)
	user, orgID := tests.VerifiedUser(t, client)

	client.ActingAs(&user).Get("/overview").AssertOK().AssertInertia("Overview").
		AssertSessionHas("org_id", orgID)
}

func TestAForeignOrgInTheSessionIsReplaced(t *testing.T) {
	client := tests.New(t)
	user, orgID := tests.VerifiedUser(t, client)
	_, foreign := tests.VerifiedUser(t, client)

	client.ActingAs(&user).WithSession(map[string]any{"org_id": foreign}).
		Get("/overview").AssertOK().
		AssertSessionHas("org_id", orgID)
}

func TestAVerifiedUserWithNoOrgIsForbidden(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/overview").AssertForbidden()
}

func TestARemovedMembershipIsNotReused(t *testing.T) {
	client := tests.New(t)
	user, first := tests.VerifiedUser(t, client)
	second, err := tests.Accounts(t).CreatePersonalOrg(client.Context(), user.ID, "Second")
	if err != nil {
		t.Fatal(err)
	}

	as := client.ActingAs(&user)
	as.Get("/overview").AssertOK().AssertSessionHas("org_id", first)

	tests.InOrg(t, client.Context(), first)
	if _, err := db.Exec(client.Context(), "delete from memberships where user_id = ? and org_id = ?", user.ID, first); err != nil {
		t.Fatal(err)
	}

	as.Get("/overview").AssertOK().AssertSessionHas("org_id", second)
}
