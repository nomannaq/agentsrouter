package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/mailtest"

	"app/internal/accounts"
	"app/mails"
	"app/tests"
)

func TestTheInviteStepSendsInvitationsAndCanBeSkipped(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	emails := mailtest.New(client)
	as := client.ActingAs(&owner)

	as.Get("/onboarding/invite").AssertOK().AssertInertia("onboarding/Invite").
		AssertPropCount("invited", 0).
		AssertProp("my_role", "owner")

	as.Post("/onboarding/invite", url.Values{"email": {"New@Example.com"}, "role": {"member"}}).
		AssertRedirect("/onboarding/invite").
		AssertInertia("onboarding/Invite").
		AssertFlash("status", "Invitation sent to new@example.com.").
		AssertProp("invited.0", "new@example.com")
	if sent := emails.Queued[mails.Invitation](); len(sent) != 1 {
		t.Fatalf("queued %d invitation emails", len(sent))
	}

	as.From("/onboarding/invite").Post("/onboarding/invite", url.Values{"email": {"bad"}, "role": {"member"}}).
		AssertRedirectBackWithErrors("email")
}

func TestTheKeyStepShowsTheKeyOnce(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	as := client.ActingAs(&owner)

	as.Get("/onboarding/key").AssertOK().AssertInertia("onboarding/Key").AssertPropMissing("new_key").AssertPropCount("agents", 0)

	created := as.Post("/onboarding/key", url.Values{"name": {"Default key"}}).AssertOK().
		AssertInertia("onboarding/Key").
		AssertHeaderContains("Cache-Control", "no-store").
		AssertProp("new_key.name", "Default key")
	secret := created.Prop[string]("new_key.key")
	if keyURL := created.Prop[string]("key_url"); !strings.HasSuffix(keyURL, "/v1/key") {
		t.Fatalf("key_url = %q, want the API's /v1/key", keyURL)
	}

	as.Get("/onboarding/key").AssertOK().AssertPropMissing("new_key").AssertDontSee(secret)
	as.From("/onboarding/key").Post("/onboarding/key", url.Values{"name": {" "}}).
		AssertRedirectBackWithErrors("name")
}

func TestAMemberSkipsStepsTheyCannotDo(t *testing.T) {
	client := tests.New(t)
	_, orgID := tests.VerifiedUser(t, client)
	member, _ := tests.VerifiedUser(t, client)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	as := client.ActingAs(&member).WithSession(map[string]any{"org_id": orgID})

	as.Get("/onboarding/invite").AssertRedirect("/onboarding/key")
	as.Get("/onboarding/key").AssertRedirect("/home")
	as.Post("/onboarding/invite", url.Values{"email": {"new@example.com"}, "role": {"member"}}).AssertForbidden()
	as.Post("/onboarding/key", url.Values{"name": {"k"}}).AssertForbidden()
	as.Get("/home").AssertOK().AssertPropCount("setup", 0).AssertProp("can_connect", false)
}

func TestTheChecklistFollowsWhatExists(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	mailtest.New(client)
	as := client.ActingAs(&owner)

	as.Get("/home").AssertOK().AssertPropCount("setup", 4).
		AssertProp("setup.0.href", "/tools").AssertProp("setup.0.done", false).
		AssertProp("setup.1.href", "/keys/agents").AssertProp("setup.1.done", false).
		AssertProp("setup.2.href", "/home#try").AssertProp("setup.2.done", false).
		AssertProp("setup.3.href", "/members").AssertProp("setup.3.done", false)

	as.Post("/onboarding/invite", url.Values{"email": {"new@example.com"}, "role": {"member"}})
	as.Post("/onboarding/key", url.Values{"name": {"k"}})

	as.Get("/home").AssertOK().AssertProp("can_connect", true).
		AssertProp("setup.0.done", false).
		AssertProp("setup.1.done", true).
		AssertProp("setup.2.done", false).
		AssertProp("setup.3.done", true)
}
