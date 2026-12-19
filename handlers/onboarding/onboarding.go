// Package onboarding is the step that creates a person's first organisation.
// The optional steps after it (invite, key) live with their resources:
// invitations.Onboarding and keys.Onboarding.
package onboarding

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/models"
	"app/services"
)

// Show asks someone with no organisation to create one. Someone who already
// belongs to one goes to the dashboard.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	ids, err := services.From(r).Accounts.OrgIDs(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(ids) > 0 {
		return web.RedirectRoute("dashboard")
	}

	return inertia.Render("Onboarding", inertia.Props{
		"suggested_name": user.Name + "'s organisation",
	})
}

// Store creates the organisation, switches the dashboard to it, and goes on to the optional steps.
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

	return web.RedirectRoute("onboarding.invite")
}
