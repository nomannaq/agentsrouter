// Package apps disconnects the apps that people connected by signing in. The
// API keys page lists them, and authorizations connects them.
package apps

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/models"
	"app/policies"
	"app/services"
)

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageKeys()); err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	orgID, _ := orgs.Current(r)
	err = services.From(r).Accounts.RevokeKey(r, orgID, models.CurrentUser(r).ID, id)
	if errors.Is(err, accounts.ErrKeyNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "App disconnected.")

	return web.RedirectRoute("keys")
}
