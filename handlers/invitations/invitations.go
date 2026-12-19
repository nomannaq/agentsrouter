// Package invitations shows an invitation, accepts it, and lets an owner or admin send and revoke them.
package invitations

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/auth"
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

// Show renders the invitation. A guest learns only that one exists, and whether
// to log in or sign up: sign-up already says when an email is taken. A signed-in
// user who has not verified their email is sent to do that, and comes back here.
// A pending invitation for someone else is the wrong-account page, which
// names neither the invited email nor the org. Every other miss is not valid.
func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")
	user := models.CurrentUser(r)
	if user == nil {
		return showGuest(r, token)
	}
	if !user.HasVerifiedEmail() {
		if err := RememberReturn(r, token); err != nil {
			return web.Fail(err)
		}

		return web.RedirectRoute("verification.notice")
	}

	view, err := services.From(r).Accounts.InvitationFor(r, token, user.Email)
	if errors.Is(err, accounts.ErrInvitationNotFound) {
		return invitationMissing(r, token, user.Email)
	}
	if err != nil {
		return web.Fail(err)
	}

	return render(&view, 0)
}

// Switch signs out and returns to this invitation. Logout replaces the
// session on this POST; the following GET stores the return path, so
// logging in comes back here.
func Switch(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	// Stops the back button from showing pages seen while logged in.
	inertia.ClearHistory(r)

	return web.RedirectRoute("invitations.show", r.PathValue("token"))
}

func showGuest(r *web.Request, token string) *web.Response {
	exists, err := services.From(r).Accounts.InvitationExists(r, token)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return render(nil, http.StatusNotFound)
	}
	hasAccount, err := services.From(r).Accounts.InvitationHasAccount(r, token)
	if err != nil {
		return web.Fail(err)
	}
	if err := RememberReturn(r, token); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Invitation", inertia.Props{"guest": true, "has_account": hasAccount})
}

func invitationMissing(r *web.Request, token, email string) *web.Response {
	exists, err := services.From(r).Accounts.InvitationExists(r, token)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return render(nil, http.StatusNotFound)
	}

	return inertia.Render("Invitation", inertia.Props{
		"invitation":    nil,
		"wrong_account": true,
		"signed_in_as":  email,
	})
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

// Decline turns the invitation down. Only the invitee can: the same token and
// verified email check as accepting.
func Decline(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	token := r.PathValue("token")
	err := services.From(r).Accounts.DeclineInvitation(r, token, user.ID, user.Email)
	if errors.Is(err, accounts.ErrInvitationNotFound) {
		return render(nil, http.StatusNotFound)
	}
	if errors.Is(err, accounts.ErrInvitationNotPending) {
		return web.RedirectRoute("invitations.show", token)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Invitation declined.")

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
