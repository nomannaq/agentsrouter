package feature_test

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"testing"

	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/internal/accounts"
	"app/mails"
	"app/tests"
)

func TestAnOwnerSeesMembersAndInvitations(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	if _, _, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, "pending@example.com", accounts.RoleMember); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Get("/members").AssertOK().AssertInertia("Members").
		AssertProp("can_manage", true).
		AssertProp("my_role", "owner").
		AssertProp("my_user_id", owner.ID).
		AssertPropCount("members", 2).
		AssertProp("members.0.user_id", owner.ID).
		AssertProp("members.0.role", "owner").
		AssertProp("members.1.user_id", member.ID).
		AssertProp("members.1.email", member.Email).
		AssertPropCount("invitations", 1).
		AssertProp("invitations.0.email", "pending@example.com").
		AssertProp("invitations.0.role", "member")
}

func TestAMemberCanViewButNotManage(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)

	as := client.ActingAs(&member)
	as.Get("/members").AssertOK().AssertInertia("Members").
		AssertProp("can_manage", false).
		AssertProp("my_role", "member").
		AssertProp("my_user_id", member.ID).
		AssertPropCount("members", 2)
	as.Post("/members/invitations", url.Values{"email": {"new@example.com"}, "role": {"member"}}).AssertForbidden()
	as.Patch(fmt.Sprintf("/members/%d", owner.ID), url.Values{"role": {"member"}}).AssertForbidden()
	as.Delete(fmt.Sprintf("/members/%d", owner.ID)).AssertForbidden()
}

func TestInvitingSendsTheEmailAndAcceptingJoins(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	invitee := client.Create(factories.User)
	email := strings.ToLower(invitee.Email)
	emails := mailtest.New(client)

	page := client.ActingAs(&owner).Post("/members/invitations", url.Values{
		"email": {strings.ToUpper(invitee.Email)},
		"role":  {"admin"},
	}).AssertRedirect("/members").AssertInertia("Members").
		AssertFlash("status", "Invitation sent to "+email+".").
		AssertPropCount("invitations", 1).
		AssertProp("invitations.0.email", email).
		AssertProp("invitations.0.role", "admin")

	sent := emails.Queued[mails.Invitation]()
	if len(sent) != 1 || !sent[0].HasTo(invitee.Email) {
		t.Fatalf("queued %d invitation emails", len(sent))
	}
	if sent[0].Mailable.OrgName != owner.Name || sent[0].Mailable.InviterName != owner.Name || sent[0].Mailable.Role != "admin" || sent[0].Mailable.Email != email {
		t.Fatalf("mailable = %+v", sent[0].Mailable)
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil || !strings.Contains(link.Path, "/invitations/") {
		t.Fatalf("accept URL = %q", sent[0].Mailable.URL)
	}
	page.AssertDontSee(path.Base(link.Path))

	client.ActingAs(&invitee).Get(link.RequestURI()).AssertOK().
		AssertInertia("Invitation").
		AssertProp("invitation.role", "admin").
		AssertProp("invitation.state", "pending")
	client.ActingAs(&invitee).Post(link.RequestURI(), url.Values{}).
		AssertRedirect("/overview").
		AssertFlash("status", "You joined "+owner.Name+".")

	role, err := tests.Accounts(t).Role(client.Context(), orgID, invitee.ID)
	if err != nil || role != accounts.RoleAdmin {
		t.Fatalf("role = %s, %v; want admin", role, err)
	}
}

func TestInvitingAMemberOrPendingInviteIsRejected(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	admin := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, admin.ID, accounts.RoleAdmin)
	as := client.ActingAs(&owner).From("/members")

	as.Post("/members/invitations", url.Values{"email": {member.Email}, "role": {"member"}}).
		AssertRedirectBackWithErrors("email").
		AssertSee("Already a member of this organisation.")
	as.Post("/members/invitations", url.Values{"email": {"new@example.com"}, "role": {"member"}}).
		AssertRedirect("/members")
	as.Post("/members/invitations", url.Values{"email": {"new@example.com"}, "role": {"admin"}}).
		AssertRedirectBackWithErrors("email").
		AssertSee("Already invited. Revoke the pending invitation to send a new one.")
	as.Post("/members/invitations", url.Values{"email": {"bad"}, "role": {"member"}}).
		AssertRedirectBackWithErrors("email")
	as.Post("/members/invitations", url.Values{"email": {"other@example.com"}, "role": {"nope"}}).
		AssertRedirectBackWithErrors("role").
		AssertSee("The selected role is invalid.")

	client.ActingAs(&admin).From("/members").Post("/members/invitations", url.Values{
		"email": {"owner-seat@example.com"},
		"role":  {"owner"},
	}).AssertRedirectBackWithErrors("role").
		AssertSee("You can't grant a role above your own.")
}

func TestRevokingAnInvitation(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	other, _ := tests.VerifiedUser(t, client)

	page := client.ActingAs(&owner).Post("/members/invitations", url.Values{
		"email": {"new@example.com"},
		"role":  {"member"},
	}).AssertRedirect("/members")
	id := page.Prop[int64]("invitations.0.id")

	client.ActingAs(&owner).Delete(fmt.Sprintf("/members/invitations/%d", id)).
		AssertRedirect("/members").
		AssertInertia("Members").
		AssertFlash("status", "Invitation revoked.").
		AssertPropCount("invitations", 0)
	client.ActingAs(&owner).Delete(fmt.Sprintf("/members/invitations/%d", id)).
		AssertRedirect("/members").
		AssertInertia("Members").
		AssertFlash("status", "Invitation revoked.")

	otherPage := client.ActingAs(&other).Post("/members/invitations", url.Values{
		"email": {"other@example.com"},
		"role":  {"member"},
	}).AssertRedirect("/members")
	otherID := otherPage.Prop[int64]("invitations.0.id")
	client.ActingAs(&owner).Delete(fmt.Sprintf("/members/invitations/%d", otherID)).AssertNotFound()
}

func TestChangingARole(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	admin := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	joinOrg(t, client.Context(), orgID, admin.ID, accounts.RoleAdmin)

	client.ActingAs(&owner).Patch(fmt.Sprintf("/members/%d", member.ID), url.Values{"role": {"admin"}}).
		AssertRedirect("/members").
		AssertInertia("Members").
		AssertFlash("status", "Role updated.").
		AssertProp("members.1.role", "admin")
	client.ActingAs(&owner).From("/members").Patch(fmt.Sprintf("/members/%d", member.ID), url.Values{"role": {"nope"}}).
		AssertRedirectBackWithErrors("role")
	client.ActingAs(&admin).Patch(fmt.Sprintf("/members/%d", owner.ID), url.Values{"role": {"member"}}).AssertForbidden()
	client.ActingAs(&owner).Patch("/members/nope", url.Values{"role": {"member"}}).AssertNotFound()

	role, err := tests.Accounts(t).Role(client.Context(), orgID, member.ID)
	if err != nil || role != accounts.RoleAdmin {
		t.Fatalf("role = %s, %v; want admin", role, err)
	}
}

func TestRemovingAMemberRevokesTheirKey(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	secret, _, err := tests.Accounts(t).CreateKey(client.Context(), orgID, member.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Delete(fmt.Sprintf("/members/%d", member.ID)).
		AssertRedirect("/members").
		AssertInertia("Members").
		AssertFlash("status", "Member removed. Their API keys were revoked.").
		AssertPropCount("members", 1)
	client.ActingAs(&owner).Delete(fmt.Sprintf("/members/%d", member.ID)).AssertNotFound()

	if _, _, err := tests.Accounts(t).Authenticate(client.Context(), secret); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("authenticate: %v", err)
	}
}

func TestTheLastOwnerCannotLeave(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)

	client.ActingAs(&owner).From("/members").Delete(fmt.Sprintf("/members/%d", owner.ID)).
		AssertRedirectBackWithErrors("role").
		AssertSee("An organisation needs at least one owner.")
	client.ActingAs(&owner).Get("/members").AssertOK().AssertProp("my_role", "owner")
}

func TestAMemberCanLeave(t *testing.T) {
	client := tests.New(t)
	member, personal := tests.VerifiedUser(t, client)
	owner, orgID := tests.VerifiedUser(t, client)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)

	as := client.ActingAs(&member)
	as.Post(fmt.Sprintf("/orgs/%d/switch", orgID), nil).
		AssertRedirect("/overview").
		AssertSessionHas("org_id", orgID)
	as.Delete(fmt.Sprintf("/members/%d", member.ID)).
		AssertRedirect("/overview").
		AssertInertia("Overview").
		AssertFlash("status", "You left "+owner.Name+".").
		AssertProp("current_org_id", personal)
}

func TestLeavingTheOnlyOrgGoesToOnboarding(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)

	as := client.ActingAs(&member)
	as.Get("/overview").AssertOK().AssertSessionHas("org_id", orgID)
	as.Delete(fmt.Sprintf("/members/%d", member.ID)).
		AssertRedirect("/overview").
		AssertFlash("status", "You left "+owner.Name+".")
	as.Get("/overview").AssertRedirect("/onboarding")
}

func TestSwitchingOrg(t *testing.T) {
	client := tests.New(t)
	user, first := tests.VerifiedUser(t, client)
	second, err := tests.Accounts(t).CreateOrg(client.Context(), user.ID, "Second")
	if err != nil {
		t.Fatal(err)
	}
	_, foreign := tests.VerifiedUser(t, client)

	client.ActingAs(&user).Post(fmt.Sprintf("/orgs/%d/switch", second), nil).
		AssertRedirect("/overview").
		AssertInertia("Overview").
		AssertSessionHas("org_id", second).
		AssertProp("current_org_id", second).
		AssertProp("orgs.0.id", first).
		AssertProp("orgs.1.id", second).
		AssertProp("orgs.1.role", "owner")
	client.ActingAs(&user).Post(fmt.Sprintf("/orgs/%d/switch", foreign), nil).
		AssertNotFound().
		AssertSessionHas("org_id", second)
	client.ActingAs(&user).Post("/orgs/nope/switch", nil).AssertNotFound()
}

// The owner sees that an invitation was declined and can send a new one.
func TestADeclinedInvitationShowsAndCanBeSentAgain(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	owner, orgID := tests.VerifiedUser(t, client)
	invitee := client.Create(factories.User)
	token, _, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, invitee.Email, accounts.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	if err := tests.Accounts(t).DeclineInvitation(client.Context(), token, invitee.ID, invitee.Email); err != nil {
		t.Fatal(err)
	}

	as := client.ActingAs(&owner)
	as.Get("/members").AssertOK().
		AssertPropCount("invitations", 1).
		AssertProp("invitations.0.state", "declined")

	as.From("/members").Post("/members/invitations", url.Values{"email": {invitee.Email}, "role": {"admin"}}).
		AssertRedirect("/members").
		AssertPropCount("invitations", 2).
		AssertProp("invitations.0.state", "pending").
		AssertProp("invitations.0.role", "admin").
		AssertProp("invitations.1.state", "declined")
}
