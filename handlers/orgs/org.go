package orgs

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/accounts"
	"app/models"
	"app/services"
)

type NameForm struct {
	Name string `json:"name"`
}

func (f *NameForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

// ManageOrg is renaming the current organisation. Only an owner may.
func ManageOrg() auth.Ability[models.User] {
	return func(ctx context.Context, _ *models.User) error {
		_, role := Current(ctx)
		switch role {
		case accounts.RoleOwner:
			return auth.Allow(true)
		case accounts.RoleAdmin, accounts.RoleMember:
			return auth.Allow(false)
		default:
			return auth.Allow(false)
		}
	}
}

// Store creates an organisation the signed-in user owns, switches to it, and
// goes on to the same optional onboarding steps as the first one.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NameForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	id, err := services.From(r).Accounts.CreateOrg(r, user.ID, form.Name)
	if err != nil {
		return web.Fail(err)
	}

	SetCurrent(r, id)
	inertia.Flash(r, "status", "Created "+form.Name+".")

	return web.RedirectRoute("onboarding.invite")
}

// Update renames the current organisation. The id comes from the session, not the request.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, ManageOrg()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NameForm]()
	if err != nil {
		return web.Fail(err)
	}

	orgID, role := Current(r)
	err = services.From(r).Accounts.RenameOrg(r, orgID, accounts.Actor{UserID: models.CurrentUser(r).ID, Role: role}, form.Name)
	if errors.Is(err, accounts.ErrRoleTooHigh) {
		return web.Abort(http.StatusForbidden)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Organisation renamed.")

	return web.RedirectRoute("settings")
}
