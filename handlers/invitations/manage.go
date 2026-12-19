package invitations

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/mails"
	"app/models"
	"app/policies"
	"app/services"
)

type invitationForm struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`
}

func (f *invitationForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Role, rule.Required),
	)
}

// Store invites an email address and queues the invitation email.
// The token is only placed in that email.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageMembers()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[invitationForm]()
	if err != nil {
		return web.Fail(err)
	}
	role, err := accounts.ParseRole(form.Role)
	if err != nil {
		return web.Invalid("role", "The selected role is invalid.")
	}

	orgID, actorRole := orgs.Current(r)
	user := models.CurrentUser(r)
	svc := services.From(r).Accounts
	token, _, err := svc.Invite(r, orgID, accounts.Actor{UserID: user.ID, Role: actorRole}, form.Email, role)
	if err != nil {
		return refuseInvite(err)
	}

	name, err := svc.OrgName(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	link, err := urls.Route(r, "invitations.show", token)
	if err != nil {
		return web.Fail(err)
	}
	err = mail.To(mail.Addr(form.Email)).Queue(r, mails.Invitation{
		OrgName:     name,
		InviterName: user.Name,
		Role:        string(role),
		URL:         link,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Invitation sent to "+form.Email+".")

	return web.RedirectRoute("members")
}

// Destroy revokes a pending invitation.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageMembers()); err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	orgID, _ := orgs.Current(r)
	err = services.From(r).Accounts.RevokeInvitation(r, orgID, models.CurrentUser(r).ID, id)
	if errors.Is(err, accounts.ErrInvitationNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Invitation revoked.")

	return web.RedirectRoute("members")
}

func refuseInvite(err error) *web.Response {
	switch {
	case errors.Is(err, accounts.ErrRoleTooHigh):
		return web.Invalid("role", "You can't grant a role above your own.")
	case errors.Is(err, accounts.ErrAlreadyMember):
		return web.Invalid("email", "Already a member of this organisation.")
	case errors.Is(err, accounts.ErrAlreadyInvited):
		return web.Invalid("email", "Already invited. Revoke the pending invitation to send a new one.")
	default:
		return web.Fail(err)
	}
}
