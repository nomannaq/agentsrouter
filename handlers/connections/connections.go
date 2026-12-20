// Package connections manages the current org's provider keys.
package connections

import (
	"cmp"
	"errors"
	"net/http"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/models"
	"app/policies"
	"app/services"
)

type listedConnection struct {
	ID           int64                     `json:"id"`
	ProviderID   string                    `json:"provider_id"`
	ProviderName string                    `json:"provider_name"`
	Hint         string                    `json:"hint"`
	State        accounts.ProviderKeyState `json:"state"`
	CreatedAt    time.Time                 `json:"created_at"`
	UpdatedAt    time.Time                 `json:"updated_at"`
	LastUsedAt   *time.Time                `json:"last_used_at"`
	VerifiedAt   *time.Time                `json:"verified_at"`
}

type listedProvider struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Homepage   string `json:"homepage"`
	DataRegion string `json:"data_region"`
	ToolCount  int    `json:"tool_count"`
	// Categories are the distinct categories of the provider's tools, sorted by label.
	Categories []listedCategory `json:"categories"`
}

type listedCategory struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type storeConnection struct {
	ProviderID string `json:"provider_id"`
	Key        string `json:"key"`
}

func (f *storeConnection) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProviderID, rule.Required, rule.Max(100)),
		rule.Field(&f.Key, rule.Required, rule.Max(4096)),
	)
}

type updateConnection struct {
	Enabled *bool `json:"enabled"`
}

func (f *updateConnection) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Enabled, rule.Required))
}

// NoStore applies to credential management responses, including failed submissions.
type NoStore struct{}

func (NoStore) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r).WithHeader("Cache-Control", "no-store")
}

func Index(r *web.Request) *web.Response {
	orgID, _ := orgs.Current(r)
	svc := services.From(r)
	rows, err := svc.Accounts.ProviderKeys(r, orgID)
	if err != nil {
		return web.Fail(err)
	}

	can, err := auth.Can(r, policies.ManageConnections())
	if err != nil {
		return web.Fail(err)
	}

	connections := make([]listedConnection, 0, len(rows))
	for _, row := range rows {
		name := row.ProviderID
		if provider, ok := svc.Catalog.Provider(row.ProviderID); ok {
			name = provider.Name
		}
		connections = append(connections, listedConnection{
			ID:           row.ID,
			ProviderID:   row.ProviderID,
			ProviderName: name,
			Hint:         row.Hint,
			State:        row.State,
			CreatedAt:    row.CreatedAt,
			UpdatedAt:    row.UpdatedAt,
			LastUsedAt:   row.LastUsedAt,
			VerifiedAt:   row.VerifiedAt,
		})
	}

	providers := []listedProvider{}
	for _, provider := range svc.Catalog.Providers() {
		if provider.OwnKeyAllowed() {
			providers = append(providers, listedProvider{
				ID:         provider.ID,
				Name:       provider.Name,
				Homepage:   provider.Homepage,
				DataRegion: string(provider.DataRegion),
				ToolCount:  len(provider.Tools),
				Categories: categoriesOf(provider),
			})
		}
	}
	slices.SortStableFunc(providers, func(a, b listedProvider) int {
		return cmp.Compare(a.Name, b.Name)
	})

	return inertia.Render("Connections", inertia.Props{
		"connections": connections,
		"providers":   providers,
		"can_manage":  can,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageConnections()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[storeConnection]()
	if err != nil {
		return web.Fail(err)
	}

	orgID, role := orgs.Current(r)
	actor := accounts.Actor{UserID: models.CurrentUser(r).ID, Role: role}
	_, err = services.From(r).Accounts.PutProviderKey(r, orgID, actor, form.ProviderID, []byte(form.Key))
	switch {
	case errors.Is(err, accounts.ErrProviderNotAllowed):
		return web.Invalid("provider_id", "This provider doesn't accept your own key yet.")
	case errors.Is(err, accounts.ErrInvalidProviderKey):
		return web.Invalid("key", "Paste the key exactly as the provider shows it, without spaces.")
	default:
		return finish(r, err, "Key saved.")
	}
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageConnections()); err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[updateConnection]()
	if err != nil {
		return web.Fail(err)
	}

	orgID, role := orgs.Current(r)
	actor := accounts.Actor{UserID: models.CurrentUser(r).ID, Role: role}
	svc := services.From(r).Accounts
	if *form.Enabled {
		return finish(r, svc.EnableProviderKey(r, orgID, actor, id), "Connection enabled.")
	}
	return finish(r, svc.DisableProviderKey(r, orgID, actor, id), "Connection disabled.")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageConnections()); err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	orgID, role := orgs.Current(r)
	actor := accounts.Actor{UserID: models.CurrentUser(r).ID, Role: role}
	err = services.From(r).Accounts.DeleteProviderKey(r, orgID, actor, id)
	return finish(r, err, "Connection deleted.")
}

func finish(r *web.Request, err error, status string) *web.Response {
	switch {
	case errors.Is(err, accounts.ErrProviderKeyNotFound):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, accounts.ErrRoleTooHigh):
		return web.Abort(http.StatusForbidden)
	case errors.Is(err, accounts.ErrProviderKeyTransition):
		inertia.Flash(r, "error", "Couldn't change this connection. Check its current status and try again.")
	case err != nil:
		return web.Fail(err)
	default:
		inertia.Flash(r, "status", status)
	}

	return web.RedirectRoute("connections")
}

// categoriesOf lists each category of the provider's tools once, sorted by label.
func categoriesOf(p catalog.Provider) []listedCategory {
	var out []listedCategory
	for _, tool := range p.Tools {
		if !slices.ContainsFunc(out, func(c listedCategory) bool { return c.Value == string(tool.Category) }) {
			out = append(out, listedCategory{Value: string(tool.Category), Label: tool.Category.Label()})
		}
	}
	slices.SortFunc(out, func(a, b listedCategory) int { return cmp.Compare(a.Label, b.Label) })
	return out
}
