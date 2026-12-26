// Package settings shows and changes the current organisation's settings.
package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/models"
	"app/policies"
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

	removes, err := services.From(r).Security.RemovesSecrets(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	canManage, err := auth.Can(r, policies.ManageSecurity())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings", inertia.Props{
		"org_name":            name,
		"can_rename":          can,
		"remove_secrets":      removes,
		"can_manage_security": canManage,
	})
}

// SecurityForm says how tool results are checked. A form without the field is
// refused, so that it can't turn the removal off by mistake.
type SecurityForm struct {
	RemoveSecrets bool `json:"remove_secrets"`
}

func (f *SecurityForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.RemoveSecrets, rule.Present))
}

// Update changes how the current organisation's tool results are checked.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageSecurity()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SecurityForm]()
	if err != nil {
		return web.Fail(err)
	}

	orgID, _ := orgs.Current(r)
	if err := services.From(r).Security.SetRemoveSecrets(r, orgID, models.CurrentUser(r).ID, form.RemoveSecrets); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Settings saved.")

	return web.RedirectRoute("settings")
}
