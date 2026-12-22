// Package orgs resolves the org a dashboard request acts in.
package orgs

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/internal/accounts"
	"app/models"
	"app/services"
)

const orgSessionKey = "org_id"

// shownOrgHeader names the org the page was showing. hooks/use-workspace-header.ts sends it.
const shownOrgHeader = "X-Workspace"

type orgKey struct{}

type current struct {
	orgID int64
	role  accounts.Role
}

// Member resolves the current org for a dashboard request.
// The membership is read on every request; a role in the session is never trusted.
type Member struct{}

func (Member) Handle(r *web.Request, next web.Next) *web.Response {
	user := r.User[models.User]()
	svc := services.From(r).Accounts

	if orgID, ok := r.Session().Value[int64](orgSessionKey); ok {
		role, err := svc.Role(r, orgID, user.ID)
		switch {
		case err == nil:
			return serve(r, next, orgID, role)
		case !errors.Is(err, accounts.ErrNotMember):
			return web.Fail(err)
		}
	}

	ids, err := svc.OrgIDs(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	for _, id := range ids {
		role, err := svc.Role(r, id, user.ID)
		switch {
		case errors.Is(err, accounts.ErrNotMember):
			continue
		case err != nil:
			return web.Fail(err)
		}

		r.Session().Put(orgSessionKey, id)

		return serve(r, next, id, role)
	}

	return web.RedirectRoute("onboarding")
}

// serve refuses a change from a page that was showing another org: the person
// switched in another tab, and their key or invitation would go to the wrong one.
// The header is only compared. The org always comes from the session.
func serve(r *web.Request, next web.Next, orgID int64, role accounts.Role) *web.Response {
	shown := r.Header.Get(shownOrgHeader)
	if r.Method != http.MethodGet && r.Method != http.MethodHead && shown != "" && shown != strconv.FormatInt(orgID, 10) {
		inertia.Flash(r, "status", "Nothing was changed, because you switched workspace in another tab. This page now shows the current workspace.")

		return web.Back()
	}

	return next(withOrg(r, orgID, role))
}

// SetCurrent stores orgID as the org later dashboard requests act in.
func SetCurrent(r *web.Request, orgID int64) {
	r.Session().Put(orgSessionKey, orgID)
}

func withOrg(r *web.Request, orgID int64, role accounts.Role) *web.Request {
	ctx := context.WithValue(r.Context(), orgKey{}, current{orgID: orgID, role: role})

	return r.WithContext(ctx)
}

// Current returns the org and role Member stored on the request.
func Current(ctx context.Context) (orgID int64, role accounts.Role) {
	value, _ := ctx.Value(orgKey{}).(current)

	return value.orgID, value.role
}
