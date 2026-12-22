// Package onboarding is the step that creates a person's first organisation,
// or joins one they were invited to. The optional steps after it (invite, key)
// live with their resources: invitations.Onboarding and keys.Onboarding.
package onboarding

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/authorizations"
	"app/handlers/orgs"
	"app/internal/accounts"
	"app/models"
	"app/services"
)

type pendingInvitation struct {
	ID        int64     `json:"id"`
	OrgName   string    `json:"org_name"`
	Role      string    `json:"role"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Show asks someone with no organisation to join one they were invited to, or
// create one. The invitations are those sent to their verified email, so this
// works even when they verified in another browser and lost the link.
// Someone who already belongs to an org goes to the dashboard.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	svc := services.From(r).Accounts
	ids, err := svc.OrgIDs(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(ids) > 0 {
		return web.RedirectRoute("dashboard")
	}

	pending, err := svc.PendingInvitationsFor(r, user.Email)
	if err != nil {
		return web.Fail(err)
	}
	invitations := make([]pendingInvitation, 0, len(pending))
	for _, view := range pending {
		invitations = append(invitations, pendingInvitation{
			ID:        view.ID,
			OrgName:   view.OrgName,
			Role:      string(view.Role),
			ExpiresAt: view.ExpiresAt,
		})
	}

	return inertia.Render("Onboarding", inertia.Props{
		"suggested_name": user.Name + "'s workspace",
		"invitations":    invitations,
	})
}

// Store creates the organisation, switches the dashboard to it, and goes on to the
// optional steps, or back to the app that someone was connecting.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[orgs.NameForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	id, err := services.From(r).Accounts.CreateOrg(r, user.ID, form.Name)
	if err != nil {
		return web.Fail(err)
	}

	orgs.SetCurrent(r, id)

	if path, ok := authorizations.PullReturn(r); ok {
		return web.Redirect(path)
	}

	return web.RedirectRoute("onboarding.invite")
}

// Join accepts an invitation sent to the user's verified email and switches to that org.
func Join(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	view, err := services.From(r).Accounts.AcceptInvitationByID(r, id, user.ID, user.Email)
	if errors.Is(err, accounts.ErrInvitationNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, accounts.ErrInvitationNotPending) {
		inertia.Flash(r, "status", "That invitation is no longer open.")

		return web.RedirectRoute("onboarding")
	}
	if err != nil {
		return web.Fail(err)
	}

	orgs.SetCurrent(r, view.OrgID)
	inertia.Flash(r, "status", "You joined "+view.OrgName+".")
	if path, ok := authorizations.PullReturn(r); ok {
		return web.Redirect(path)
	}

	return web.RedirectRoute("dashboard")
}

// Decline turns down an invitation sent to the user's verified email.
func Decline(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	err = services.From(r).Accounts.DeclineInvitationByID(r, id, user.ID, user.Email)
	if errors.Is(err, accounts.ErrInvitationNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, accounts.ErrInvitationNotPending) {
		inertia.Flash(r, "status", "That invitation is no longer open.")

		return web.RedirectRoute("onboarding")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Invitation declined.")

	return web.RedirectRoute("onboarding")
}
