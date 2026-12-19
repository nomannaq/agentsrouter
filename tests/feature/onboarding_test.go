package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/internal/accounts"
	"app/tests"
)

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
