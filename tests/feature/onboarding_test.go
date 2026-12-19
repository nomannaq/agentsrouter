package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/internal/accounts"
	"app/tests"
)

// The invitee verified in another browser, so the invitation link was lost:
// onboarding offers the invitations sent to their verified email.
func TestOnboardingOffersInvitationsWithoutTheLink(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	invitee := client.Create(factories.User)
	other := client.Create(factories.User)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	if _, _, err := tests.Accounts(t).Invite(client.Context(), orgID, actor, invitee.Email, accounts.RoleMember); err != nil {
		t.Fatal(err)
	}
	pending, err := tests.Accounts(t).PendingInvitationsFor(client.Context(), invitee.Email)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pending = %v, %v", pending, err)
	}
	path := fmt.Sprintf("/onboarding/invitations/%d", pending[0].ID)

	client.ActingAs(&other).Get("/onboarding").AssertOK().AssertPropCount("invitations", 0)
	client.ActingAs(&other).Post(path, nil).AssertNotFound()
	client.ActingAs(&other).Post(path+"/decline", nil).AssertNotFound()

	as := client.ActingAs(&invitee)
	as.Get("/overview").AssertRedirect("/onboarding")
	as.Get("/onboarding").AssertOK().
		AssertPropCount("invitations", 1).
		AssertProp("invitations.0.org_name", owner.Name).
		AssertProp("invitations.0.role", "member")
	as.Post(path, nil).
		AssertRedirect("/overview").
		AssertFlash("status", "You joined "+owner.Name+".").
		AssertSessionHas("org_id", orgID)
	as.Get("/onboarding").AssertRedirect("/overview")
}

func TestDecliningFromOnboarding(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	invitee := client.Create(factories.User)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	if _, _, err := tests.Accounts(t).Invite(client.Context(), orgID, actor, invitee.Email, accounts.RoleMember); err != nil {
		t.Fatal(err)
	}
	pending, err := tests.Accounts(t).PendingInvitationsFor(client.Context(), invitee.Email)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pending = %v, %v", pending, err)
	}
	path := fmt.Sprintf("/onboarding/invitations/%d", pending[0].ID)

	as := client.ActingAs(&invitee)
	as.Post(path+"/decline", nil).
		AssertRedirect("/onboarding").
		AssertFlash("status", "Invitation declined.").
		AssertPropCount("invitations", 0)
	as.Post(path, nil).
		AssertRedirect("/onboarding").
		AssertFlash("status", "That invitation is no longer open.")
}

func TestOnboardingRequiresAVerifiedUser(t *testing.T) {
	client := tests.New(t)
	unverified := client.Create(factories.User.State(factories.Unverified))

	client.Get("/onboarding").AssertRedirect("/login")
	client.ActingAs(&unverified).Get("/onboarding").AssertRedirect("/email/verify")
}

func TestAVerifiedUserWithNoOrgCreatesOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	as := client.ActingAs(&user)

	as.Get("/overview").AssertRedirect("/onboarding")
	as.Get("/onboarding").AssertOK().AssertInertia("Onboarding").
		AssertProp("suggested_name", user.Name+"'s organisation")

	as.From("/onboarding").Post("/onboarding", url.Values{"name": {"   "}}).
		AssertRedirectBackWithErrors("name")
	as.From("/onboarding").Post("/onboarding", url.Values{"name": {strings.Repeat("a", 101)}}).
		AssertRedirectBackWithErrors("name")

	res := as.Post("/onboarding", url.Values{"name": {"  Ada Lab  "}})
	ids, err := tests.Accounts(t).OrgIDs(client.Context(), user.ID)
	if err != nil || len(ids) != 1 {
		t.Fatalf("orgs = %v, %v; want 1", ids, err)
	}
	orgID := ids[0]

	role, err := tests.Accounts(t).Role(client.Context(), orgID, user.ID)
	if err != nil || role != accounts.RoleOwner {
		t.Fatalf("role = %s, %v; want owner", role, err)
	}

	tests.InOrg(t, client.Context(), orgID)
	name, err := db.SelectOne[string](client.Context(), "select name from orgs where id = ?", orgID)
	if err != nil || name != "Ada Lab" {
		t.Fatalf("name = %q, %v; want Ada Lab", name, err)
	}
	var event struct {
		Actor  *int64 `db:"actor_user_id"`
		Target int64  `db:"target_id"`
	}
	if err := db.SelectOneInto(client.Context(), &event, "select actor_user_id, target_id from audit_events where org_id = ? and action = ?", orgID, string(accounts.AuditOrgCreated)); err != nil {
		t.Fatal(err)
	}
	if event.Actor == nil || *event.Actor != user.ID || event.Target != orgID {
		t.Fatalf("audit = %+v, want actor %d target %d", event, user.ID, orgID)
	}

	res.AssertRedirect("/onboarding/invite").
		AssertInertia("onboarding/Invite").
		AssertSessionHas("org_id", orgID).
		AssertProp("current_org_id", orgID)
	as.Get("/onboarding").AssertRedirect("/overview")
}
