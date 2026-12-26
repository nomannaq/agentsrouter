// Package settings shows and changes the current organisation's settings.
package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/security"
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

	checks, err := services.From(r).Security.Settings(r, orgID)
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
		"refuse_secrets":      checks.RefuseSecrets,
		"remove_secrets":      checks.RemoveSecrets,
		"warn_injection":      checks.WarnInjection,
		"has_detector":        services.From(r).Security.HasDetector(),
		"can_manage_security": canManage,
	})
}

// SecurityForm says how calls and their results are checked. A form without one of the
// fields is refused, so that it can't turn anything off by mistake.
type SecurityForm struct {
	RefuseSecrets bool `json:"refuse_secrets"`
	RemoveSecrets bool `json:"remove_secrets"`
	WarnInjection bool `json:"warn_injection"`
}

func (f *SecurityForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.RefuseSecrets, rule.Present), rule.Field(&f.RemoveSecrets, rule.Present), rule.Field(&f.WarnInjection, rule.Present))
}

// Update changes how the current organisation's calls and their results are checked.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageSecurity()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SecurityForm]()
	if err != nil {
		return web.Fail(err)
	}

	orgID, _ := orgs.Current(r)
	if err := services.From(r).Security.SaveSettings(r, orgID, models.CurrentUser(r).ID, security.Settings(form)); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Settings saved.")

	return web.RedirectRoute("settings")
}
