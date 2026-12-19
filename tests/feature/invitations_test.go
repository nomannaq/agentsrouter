package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/mail"

	"app/database/factories"
	"app/internal/accounts"
	"app/mails"
	"app/tests"
)

func TestAnInviteeAcceptsTheInvitation(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	invitee := client.Create(factories.User)
	token, _, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, invitee.Email, accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}

	path := "/invitations/" + token
	client.Get(path).AssertRedirect("/login")

	other := client.Create(factories.User)
	client.ActingAs(&other).Get(path).AssertNotFound().
		AssertInertia("Invitation").
		AssertProp("invitation", nil)

	client.ActingAs(&invitee).Get(path).AssertOK().
		AssertInertia("Invitation").
		AssertProp("invitation.org_name", owner.Name).
		AssertProp("invitation.role", "member").
		AssertProp("invitation.state", "pending")

	client.ActingAs(&invitee).Post(path, url.Values{}).
		AssertRedirect("/overview").
		AssertInertia("Overview").
		AssertFlash("status", "You joined "+owner.Name+".").
		AssertSessionHas("org_id", orgID)
}

func TestInvitationMailRendersTheOrgAndAcceptURL(t *testing.T) {
	client := tests.New(t)
	const acceptURL = "https://agentsrouter.test/invitations/token"
	email, err := mail.Render(client.Context(), mails.Invitation{
		OrgName:     "Northwind",
		InviterName: "Ada",
		Role:        "member",
		URL:         acceptURL,
	})
	if err != nil {
		t.Fatal(err)
	}
	if email.Subject != "You're invited to join Northwind on agentsrouter" {
		t.Fatalf("subject = %q", email.Subject)
	}
	for _, body := range []string{email.HTML, email.Text} {
		if !strings.Contains(body, "Northwind") || !strings.Contains(body, acceptURL) || !strings.Contains(body, "Ada") {
			t.Fatalf("body missing the org or the accept URL: %q", body)
		}
	}
}
