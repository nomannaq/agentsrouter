package feature_test

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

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
	client.Get(path).AssertOK().AssertInertia("Invitation").
		AssertProp("guest", true).
		AssertProp("has_account", true).
		AssertDontSee(invitee.Email)

	other := client.Create(factories.User)
	client.ActingAs(&other).Get(path).AssertOK().
		AssertInertia("Invitation").
		AssertProp("invitation", nil).
		AssertProp("wrong_account", true).
		AssertProp("signed_in_as", other.Email).
		AssertDontSee(invitee.Email).
		AssertDontSee(owner.Name)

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

// An account stored before emails were lowercased still counts as an account.
func TestAGuestWithAMixedCaseAccountIsSentToLogIn(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	invitee := client.Create(factories.User)
	if _, err := db.Exec(client.Context(), "update users set email = ? where id = ?", "Mixed.Case@Example.com", invitee.ID); err != nil {
		t.Fatal(err)
	}
	token, _, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, "mixed.case@example.com", accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/invitations/"+token).AssertOK().AssertProp("has_account", true)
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

func TestABadTokenIsNotAWrongAccount(t *testing.T) {
	client := tests.New(t)
	user, _ := tests.VerifiedUser(t, client)

	client.ActingAs(&user).Get("/invitations/not-a-real-token").AssertNotFound().
		AssertInertia("Invitation").
		AssertProp("invitation", nil).
		AssertPropMissing("wrong_account").
		AssertPropMissing("signed_in_as")
}

func TestSwitchingAccountsComesBackToTheInvitation(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	invitee := client.Create(factories.User)
	other, _ := tests.VerifiedUser(t, client)
	token, _, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, invitee.Email, accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}

	path := "/invitations/" + token
	client.Post("/login", url.Values{"email": {other.Email}, "password": {"password"}}).
		AssertRedirect("/overview")

	client.Post(path+"/switch", nil).
		AssertRedirect(path).
		AssertGuest()

	// GET /keys sets the intended URL. The invitation page stores its own return path, which login follows.
	client.Get("/keys").AssertRedirect("/login")
	client.Get(path).AssertOK().AssertInertia("Invitation").AssertProp("guest", true)
	client.Post("/login", url.Values{"email": {invitee.Email}, "password": {"password"}}).
		AssertRedirect(path)
}

func TestRevokedAndExpiredInvitations(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	invitee := client.Create(factories.User)
	other := client.Create(factories.User)
	svc := tests.Accounts(t)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}

	revoked, revokedID, err := svc.Invite(ctx, orgID, actor, invitee.Email, accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeInvitation(ctx, orgID, owner.ID, revokedID); err != nil {
		t.Fatal(err)
	}

	later := client.Create(factories.User)
	expired, expiredID, err := svc.Invite(ctx, orgID, actor, later.Email, accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	tests.InOrg(t, ctx, orgID)
	if _, err := db.Exec(ctx, "update invitations set expires_at = now() - interval '1 day' where id = ?", expiredID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ExpireInvitations(ctx); err != nil {
		t.Fatal(err)
	}

	revokedPath := "/invitations/" + revoked
	client.ActingAs(&invitee).Get(revokedPath).AssertOK().
		AssertInertia("Invitation").
		AssertProp("invitation.state", "revoked").
		AssertPropMissing("wrong_account")
	client.ActingAs(&other).Get(revokedPath).AssertNotFound().
		AssertInertia("Invitation").
		AssertPropMissing("wrong_account")

	expiredPath := "/invitations/" + expired
	client.ActingAs(&later).Get(expiredPath).AssertOK().
		AssertInertia("Invitation").
		AssertProp("invitation.state", "expired").
		AssertPropMissing("wrong_account")
	client.ActingAs(&other).Get(expiredPath).AssertNotFound().
		AssertInertia("Invitation").
		AssertPropMissing("wrong_account")
}

func TestInvitationExistsOnlyWhilePending(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := tests.VerifiedUser(t, client)
	svc := tests.Accounts(t)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}

	pending, _, err := svc.Invite(ctx, orgID, actor, "pending@example.com", accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	assertInvitationExists(t, ctx, pending, true)

	revoked, revokedID, err := svc.Invite(ctx, orgID, actor, "revoked@example.com", accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeInvitation(ctx, orgID, owner.ID, revokedID); err != nil {
		t.Fatal(err)
	}
	assertInvitationExists(t, ctx, revoked, false)

	expired, expiredID, err := svc.Invite(ctx, orgID, actor, "expired@example.com", accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	tests.InOrg(t, ctx, orgID)
	if _, err := db.Exec(ctx, "update invitations set expires_at = now() - interval '1 day' where id = ?", expiredID); err != nil {
		t.Fatal(err)
	}
	assertInvitationExists(t, ctx, expired, false)
	if _, err := svc.ExpireInvitations(ctx); err != nil {
		t.Fatal(err)
	}
	assertInvitationExists(t, ctx, expired, false)

	member := client.Create(factories.User)
	accepted, _, err := svc.Invite(ctx, orgID, actor, member.Email, accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AcceptInvitation(ctx, accepted, member.ID, member.Email); err != nil {
		t.Fatal(err)
	}
	assertInvitationExists(t, ctx, accepted, false)

	doomedOwner, doomedOrg := tests.VerifiedUser(t, client)
	doomed, _, err := svc.Invite(ctx, doomedOrg, accounts.Actor{UserID: doomedOwner.ID, Role: accounts.RoleOwner}, "doomed@example.com", accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	assertInvitationExists(t, ctx, doomed, true)
	tests.InOrg(t, ctx, doomedOrg)
	if _, err := db.Exec(ctx, "update orgs set deleted_at = now() where id = ?", doomedOrg); err != nil {
		t.Fatal(err)
	}
	assertInvitationExists(t, ctx, doomed, false)

	assertInvitationExists(t, ctx, "no-such-token", false)
	assertInvitationExists(t, ctx, pending, true)
}

func TestAGuestSeesAnInvitationWithoutItsDetails(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	const email = "guest@example.com"
	token, _, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, email, accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/invitations/"+token).AssertOK().
		AssertInertia("Invitation").
		AssertProp("guest", true).
		AssertPropMissing("invitation").
		AssertDontSee(owner.Name).
		AssertDontSee(email)
}

func TestAGuestWithABadTokenIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/invitations/not-a-real-token").AssertNotFound().
		AssertInertia("Invitation").
		AssertProp("invitation", nil).
		AssertPropMissing("guest").
		AssertPropMissing("wrong_account")
}

func TestAGuestWhoSignsUpReturnsToTheInvitation(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner, orgID := tests.VerifiedUser(t, client)
	const email = "new@example.com"
	token, _, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, email, accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	path := "/invitations/" + token

	client.Get(path).AssertOK().
		AssertProp("guest", true).
		AssertProp("has_account", false).
		AssertDontSee(email)
	client.Post("/register", url.Values{
		"name":                  {"Ada"},
		"email":                 {email},
		"password":              {"correct horse"},
		"password_confirmation": {"correct horse"},
	}).AssertRedirect("/email/verify")

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(link.RequestURI()).AssertRedirect(path).AssertInertia("Invitation")

	userID, err := db.SelectOne[int64](client.Context(), "select id from users where email = ?", email)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := tests.Accounts(t).OrgIDs(client.Context(), userID)
	if err != nil || len(ids) != 0 {
		t.Fatalf("orgs before accept = %v, %v; want none", ids, err)
	}

	client.Post(path, nil).AssertRedirect("/overview").AssertInertia("Overview").AssertSessionHas("org_id", orgID)
	ids, err = tests.Accounts(t).OrgIDs(client.Context(), userID)
	if err != nil || len(ids) != 1 || ids[0] != orgID {
		t.Fatalf("orgs = %v, %v; want [%d]", ids, err, orgID)
	}
	role, err := tests.Accounts(t).Role(client.Context(), orgID, userID)
	if err != nil || role != accounts.RoleMember {
		t.Fatalf("role = %s, %v; want member", role, err)
	}
	client.Get("/onboarding").AssertRedirect("/overview")
}

func TestAGuestWhoLogsInReturnsToTheInvitation(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	invitee := client.Create(factories.User)
	token, _, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, invitee.Email, accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	path := "/invitations/" + token

	client.Get(path).AssertOK().AssertProp("guest", true)
	client.Post("/login", url.Values{"email": {invitee.Email}, "password": {"password"}}).
		AssertRedirect(path)
}

func TestAnUnverifiedUserReturnsToTheInvitationAfterVerifying(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner, orgID := tests.VerifiedUser(t, client)
	invitee := client.Create(factories.User.State(factories.Unverified))
	token, _, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, invitee.Email, accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	path := "/invitations/" + token

	client.Post("/login", url.Values{"email": {invitee.Email}, "password": {"password"}}).
		AssertRedirect("/overview")
	client.Get(path).AssertRedirect("/email/verify")
	client.Post("/email/verification-notification", nil)

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(link.RequestURI()).AssertRedirect(path)
}

// Verified in another tab, then pressed Resend here: back to the invitation, not the dashboard.
func TestResendAfterVerifyingReturnsToTheInvitation(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	owner, orgID := tests.VerifiedUser(t, client)
	const email = "late@example.com"
	token, _, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, email, accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	path := "/invitations/" + token

	client.Get(path).AssertOK()
	client.Post("/register", url.Values{
		"name":                  {"Ada"},
		"email":                 {email},
		"password":              {"correct horse"},
		"password_confirmation": {"correct horse"},
	}).AssertRedirect("/email/verify")
	if _, err := db.Exec(client.Context(), "update users set email_verified_at = now() where email = ?", email); err != nil {
		t.Fatal(err)
	}

	client.Post("/email/verification-notification", nil).AssertRedirect(path)
}

func TestAnInviteeDeclinesTheInvitation(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	invitee := client.Create(factories.User)
	other := client.Create(factories.User)
	token, id, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, invitee.Email, accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	path := "/invitations/" + token

	client.Post(path+"/decline", nil).AssertRedirect("/login")
	client.ActingAs(&other).Post(path+"/decline", nil).AssertNotFound()

	client.ActingAs(&invitee).Post(path+"/decline", nil).
		AssertRedirect("/overview").
		AssertFlash("status", "Invitation declined.")
	client.ActingAs(&invitee).Get(path).AssertOK().
		AssertProp("invitation.state", "declined")
	client.ActingAs(&invitee).Post(path, nil).AssertRedirect(path)

	ids, err := tests.Accounts(t).OrgIDs(client.Context(), invitee.ID)
	if err != nil || len(ids) != 0 {
		t.Fatalf("orgs = %v, %v; want none", ids, err)
	}
	tests.InOrg(t, client.Context(), orgID)
	actor, err := db.SelectOne[int64](client.Context(), "select actor_user_id from audit_events where org_id = ? and action = ? and target_id = ?", orgID, string(accounts.AuditInvitationDeclined), id)
	if err != nil || actor != invitee.ID {
		t.Fatalf("declined audit actor = %d, %v; want %d", actor, err, invitee.ID)
	}
}

func assertInvitationExists(t *testing.T, ctx context.Context, token string, want bool) {
	t.Helper()

	got, err := tests.Accounts(t).InvitationExists(ctx, token)
	if err != nil || got != want {
		t.Fatalf("InvitationExists = %v, %v; want %v", got, err, want)
	}
}

// A dead link still offers a way on: logging in for a guest, the dashboard when signed in.
func TestAnInvalidInvitationOffersAWayOn(t *testing.T) {
	client := tests.New(t)
	user, _ := tests.VerifiedUser(t, client)

	client.Get("/invitations/not-a-real-token").AssertNotFound().AssertProp("user", nil)
	client.ActingAs(&user).Get("/invitations/not-a-real-token").AssertNotFound().
		AssertProp("user.email", user.Email)
}
