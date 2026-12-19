// Package settings shows the current organisation's settings.
package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	orgID, _ := orgs.Current(r)
	name, err := services.From(r).Accounts.OrgName(r, orgID)
	if err != nil {
		return web.Fail(err)
	}

	can, err := auth.Can(r, orgs.ManageOrg())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings", inertia.Props{
		"org_name":   name,
		"can_rename": can,
	})
}
