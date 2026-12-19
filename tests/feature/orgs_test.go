package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/internal/accounts"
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

func TestAVerifiedUserWithNoOrgGoesToOnboarding(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/overview").AssertRedirect("/onboarding")
}

func TestARemovedMembershipIsNotReused(t *testing.T) {
	client := tests.New(t)
	user, first := tests.VerifiedUser(t, client)
	second, err := tests.Accounts(t).CreateOrg(client.Context(), user.ID, "Second")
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

func TestCreatingAnOrgSwitchesToIt(t *testing.T) {
	client := tests.New(t)
	user, first := tests.VerifiedUser(t, client)

	res := client.ActingAs(&user).Post("/orgs", url.Values{"name": {"Second"}})
	ids, err := tests.Accounts(t).OrgIDs(client.Context(), user.ID)
	if err != nil || len(ids) != 2 || ids[0] != first {
		t.Fatalf("orgs = %v, %v; want %d first", ids, err, first)
	}
	second := ids[1]

	res.AssertRedirect("/onboarding/invite").
		AssertInertia("onboarding/Invite").
		AssertFlash("status", "Created Second.").
		AssertSessionHas("org_id", second).
		AssertProp("current_org_id", second).
		AssertProp("orgs.0.id", first).
		AssertProp("orgs.0.name", user.Name).
		AssertProp("orgs.1.id", second).
		AssertProp("orgs.1.name", "Second").
		AssertProp("orgs.1.role", "owner")
}

func TestAnOwnerRenamesTheCurrentOrg(t *testing.T) {
	client := tests.New(t)
	user, _ := tests.VerifiedUser(t, client)

	client.ActingAs(&user).Patch("/org", url.Values{"name": {"Renamed"}}).
		AssertRedirect("/settings").
		AssertInertia("Settings").
		AssertFlash("status", "Organisation renamed.").
		AssertProp("org_name", "Renamed").
		AssertProp("can_rename", true)
}

func TestAnAdminCannotRenameTheOrg(t *testing.T) {
	client := tests.New(t)
	_, orgID := tests.VerifiedUser(t, client)
	admin, _ := tests.VerifiedUser(t, client)
	joinOrg(t, client.Context(), orgID, admin.ID, accounts.RoleAdmin)

	client.ActingAs(&admin).Post(fmt.Sprintf("/orgs/%d/switch", orgID), nil).
		AssertRedirect("/overview").
		AssertSessionHas("org_id", orgID)
	client.ActingAs(&admin).Patch("/org", url.Values{"name": {"Nope"}}).AssertForbidden()
}
