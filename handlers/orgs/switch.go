package orgs

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/internal/accounts"
	"app/models"
	"app/services"
)

// Switch makes id the org later dashboard requests act in.
func Switch(r *web.Request) *web.Response {
	orgID, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := services.From(r).Accounts.Role(r, orgID, models.CurrentUser(r).ID); err != nil {
		if errors.Is(err, accounts.ErrNotMember) {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	SetCurrent(r, orgID)

	return web.RedirectRoute("dashboard")
}
