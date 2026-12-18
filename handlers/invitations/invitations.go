// Package invitations shows an invitation, accepts it, and lets an owner or admin send and revoke them.
package invitations

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/models"
	"app/services"
)

type pageInvitation struct {
	OrgName   string    `json:"org_name"`
	Role      string    `json:"role"`
	State     string    `json:"state"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Show renders the invitation for the signed-in user's email.
// A token that belongs to someone else renders the same not-valid page.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	view, err := services.From(r).Accounts.InvitationFor(r, r.PathValue("token"), user.Email)
	if errors.Is(err, accounts.ErrInvitationNotFound) {
		return render(nil, http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return render(&view, 0)
}

// Update accepts the invitation and switches the dashboard to that org.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	token := r.PathValue("token")
	view, err := services.From(r).Accounts.AcceptInvitation(r, token, user.ID, user.Email)
	if errors.Is(err, accounts.ErrInvitationNotFound) {
		return render(nil, http.StatusNotFound)
	}
	if errors.Is(err, accounts.ErrInvitationNotPending) {
		return web.RedirectRoute("invitations.show", token)
	}
	if err != nil {
		return web.Fail(err)
	}

	orgs.SetCurrent(r, view.OrgID)
	inertia.Flash(r, "status", "You joined "+view.OrgName+".")

	return web.RedirectRoute("dashboard")
}

func render(view *accounts.InvitationView, status int) *web.Response {
	var invitation any
	if view != nil {
		invitation = pageInvitation{
			OrgName:   view.OrgName,
			Role:      string(view.Role),
			State:     string(view.State),
			ExpiresAt: view.ExpiresAt,
		}
	}

	res := inertia.Render("Invitation", inertia.Props{"invitation": invitation})
	if status != 0 {
		res.WithStatus(status)
	}

	return res
}
