// Package overview is the dashboard's first page.
package overview

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/policies"
	"app/services"
)

// setupStep is one item of the "Get started" checklist. Done is worked out
// from what exists, so skipping a step during onboarding needs no flag.
type setupStep struct {
	Title string `json:"title"`
	Href  string `json:"href"`
	Done  bool   `json:"done"`
}

// Index shows the checklist steps the person is allowed to do.
func Index(r *web.Request) *web.Response {
	orgID, _ := orgs.Current(r)
	svc := services.From(r).Accounts
	steps := []setupStep{}

	canInvite, err := auth.Can(r, policies.ManageMembers())
	if err != nil {
		return web.Fail(err)
	}
	if canInvite {
		members, err := svc.Members(r, orgID)
		if err != nil {
			return web.Fail(err)
		}
		invitations, err := svc.Invitations(r, orgID)
		if err != nil {
			return web.Fail(err)
		}
		invited := slices.ContainsFunc(invitations, accounts.Invitation.Pending)
		steps = append(steps, setupStep{Title: "Invite your team", Href: "/members", Done: len(members) > 1 || invited})
	}

	canKeys, err := auth.Can(r, policies.ManageKeys())
	if err != nil {
		return web.Fail(err)
	}
	if canKeys {
		keys, err := svc.Keys(r, orgID)
		if err != nil {
			return web.Fail(err)
		}
		active := false
		for _, key := range keys {
			active = active || key.RevokedAt == nil
		}
		steps = append(steps, setupStep{Title: "Connect an agent or create an API key", Href: "/keys/agents", Done: active})
	}

	return inertia.Render("Overview", inertia.Props{"setup": steps, "can_connect": canKeys})
}
