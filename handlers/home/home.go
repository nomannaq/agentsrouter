// Package home is the dashboard's first page: how to get to a first call, and
// after that what needs attention and what happened lately.
package home

import (
	"context"
	"slices"
	"sync"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/activity"
	"app/handlers/api"
	"app/handlers/orgs"
	"app/handlers/tools"
	"app/internal/accounts"
	"app/internal/billing"
	"app/policies"
	"app/services"
)

const latestCalls = 5

// setupStep is one item of the "Get started" checklist. Done is worked out
// from what exists, so skipping a step during onboarding needs no flag.
type setupStep struct {
	Title string `json:"title"`
	Href  string `json:"href"`
	Done  bool   `json:"done"`
}

// Index shows everyone the calls, and the steps and warnings to those who can
// act on them. The page polls some of the props, so each loads only what it needs.
func Index(r *web.Request) *web.Response {
	orgID, _ := orgs.Current(r)
	svc := services.From(r)
	canKeys, err := auth.Can(r, policies.ManageKeys())
	if err != nil {
		return web.Fail(err)
	}
	canProviders, err := auth.Can(r, policies.ManageProviderKeys())
	if err != nil {
		return web.Fail(err)
	}
	canInvite, err := auth.Can(r, policies.ManageMembers())
	if err != nil {
		return web.Fail(err)
	}
	mcpURL, err := api.URL(r, "api.mcp")
	if err != nil {
		return web.Fail(err)
	}

	keys := sync.OnceValues(func() ([]accounts.Key, error) { return svc.Accounts.Keys(r, orgID) })
	providers := sync.OnceValues(func() (map[string]tools.Provider, error) {
		saved, err := svc.Accounts.ProviderKeys(r, orgID)
		if err != nil {
			return nil, err
		}

		return tools.ListProviders(r, saved)
	})
	calls := sync.OnceValues(func() ([]activity.Call, error) {
		rows, err := keys()
		if err != nil {
			return nil, err
		}

		return activity.Latest(r, orgID, rows, latestCalls)
	})

	return inertia.Render("Home", inertia.Props{
		"can_connect":          canKeys,
		"can_manage_providers": canProviders,
		"mcp_url":              mcpURL,
		"calls":                func(context.Context) ([]activity.Call, error) { return calls() },
		"totals": func(ctx context.Context) ([]activity.Totals, error) {
			return activity.Since(ctx, orgID, billing.MonthStart(date.Now(ctx)))
		},
		"attention": func(ctx context.Context) ([]warning, error) {
			return warnings(ctx, orgID, canKeys, keys, providers)
		},
		"prompts": func(context.Context) ([]listedPrompt, error) {
			listed, err := providers()

			return listPrompts(listed), err
		},
		"setup": func(ctx context.Context) ([]setupStep, error) {
			now := date.Now(ctx)
			steps := []setupStep{}
			if canProviders {
				listed, err := providers()
				if err != nil {
					return nil, err
				}
				steps = append(steps, setupStep{Title: "Connect a provider", Href: "/tools", Done: anyConnected(listed)})
			}
			if canKeys {
				rows, err := keys()
				if err != nil {
					return nil, err
				}
				active := slices.ContainsFunc(rows, func(key accounts.Key) bool { return key.Status(now) == accounts.KeyStatusActive })
				made, err := calls()
				if err != nil {
					return nil, err
				}
				steps = append(steps,
					setupStep{Title: "Connect an agent or create an API key", Href: "/keys/agents", Done: active},
					setupStep{Title: "Make a first call", Href: "/home#try", Done: len(made) > 0})
			}
			if canInvite {
				invited, err := hasInvited(ctx, orgID)
				if err != nil {
					return nil, err
				}
				steps = append(steps, setupStep{Title: "Invite your team", Href: "/members", Done: invited})
			}

			return steps, nil
		},
	})
}

func anyConnected(listed map[string]tools.Provider) bool {
	for _, provider := range listed {
		if provider.Connected {
			return true
		}
	}

	return false
}

func hasInvited(ctx context.Context, orgID int64) (bool, error) {
	svc := services.From(ctx).Accounts
	members, err := svc.Members(ctx, orgID)
	if err != nil {
		return false, err
	}
	if len(members) > 1 {
		return true, nil
	}
	invitations, err := svc.Invitations(ctx, orgID)

	return slices.ContainsFunc(invitations, accounts.Invitation.Pending), err
}
