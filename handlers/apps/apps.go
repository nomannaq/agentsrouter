// Package apps is the Apps tab of the Tools page: apps such as GitHub that
// people sign in to with their own account, so that their agents can read it.
package apps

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

type listedApp struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Access says what agents can read.
	Access    string `json:"access"`
	ToolCount int    `json:"tool_count"`
	// ManageURL is where the person chooses what we can see at the app, or empty.
	ManageURL string `json:"manage_url"`
	// Account is the person's own, or null.
	Account *listedAccount `json:"account"`
}

type listedAccount struct {
	ID        int64                       `json:"id"`
	AppName   string                      `json:"app_name"`
	OwnerName string                      `json:"owner_name"`
	Label     string                      `json:"label"`
	State     accounts.LinkedAccountState `json:"state"`
	KeyIDs    []int64                     `json:"key_ids"`
	// SendOutKeyIDs are those of them that may also send data out.
	SendOutKeyIDs []int64    `json:"send_out_key_ids"`
	CreatedAt     time.Time  `json:"created_at"`
	LastUsedAt    *time.Time `json:"last_used_at"`
}

// listedKey is an API key or connected agent that the person may let use an account.
type listedKey struct {
	ID   int64            `json:"id"`
	Name string           `json:"name"`
	Kind accounts.KeyKind `json:"kind"`
}

type updateAccount struct {
	KeyIDs        []int64 `json:"key_ids"`
	SendOutKeyIDs []int64 `json:"send_out_key_ids"`
}

func (f *updateAccount) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.KeyIDs, rule.Max(1000)),
		rule.Field(&f.SendOutKeyIDs, rule.Max(1000)),
	)
}

// Index shows people their own accounts. Owners and admins also see who else
// connected what, but not with which keys.
func Index(r *web.Request) *web.Response {
	can, err := auth.Can(r, policies.ManageKeys())
	if err != nil {
		return web.Fail(err)
	}
	orgID, _ := orgs.Current(r)
	userID := models.CurrentUser(r).ID
	svc := services.From(r)
	linked, err := svc.Accounts.LinkedAccounts(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	keys, err := svc.Accounts.Keys(r, orgID)
	if err != nil {
		return web.Fail(err)
	}

	own, others := map[string]*listedAccount{}, []listedAccount{}
	for _, account := range linked {
		shown := show(account, svc.Catalog)
		switch {
		case account.UserID == userID:
			own[account.ProviderID] = &shown
		case can:
			shown.KeyIDs, shown.SendOutKeyIDs = []int64{}, []int64{}
			others = append(others, shown)
		}
	}
	apps := []listedApp{}
	for _, provider := range svc.Catalog.Providers() {
		if !isApp(provider) {
			continue
		}
		apps = append(apps, listedApp{
			ID: provider.ID, Name: provider.Name, Access: provider.Access, ToolCount: len(provider.Tools),
			ManageURL: svc.Linking.ManageURL(provider.ID), Account: own[provider.ID],
		})
	}

	return inertia.Render("Apps", inertia.Props{
		"apps":       apps,
		"others":     others,
		"keys":       ownKeys(keys, userID),
		"can_manage": can,
		// GitHub sends people back with this when an owner there must approve first.
		"waiting_for_approval": r.URL.Query().Get("setup_action") == "request",
	})
}

// Update chooses which of the person's keys and connected agents may use their account.
func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[updateAccount]()
	if err != nil {
		return web.Fail(err)
	}

	orgID, role := orgs.Current(r)
	actor := accounts.Actor{UserID: models.CurrentUser(r).ID, Role: role}
	err = services.From(r).Accounts.AllowKeys(r, orgID, actor, id, form.KeyIDs, form.SendOutKeyIDs)
	switch {
	case errors.Is(err, accounts.ErrLinkedAccountNotFound):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, accounts.ErrKeyNotFound):
		return web.Invalid("key_ids", "One of these keys can't be used anymore. Reload the page and choose again.")
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Saved.")

	return web.RedirectRoute("apps")
}

// Destroy ends the access. People end their own; owners and admins anyone's.
func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	orgID, role := orgs.Current(r)
	actor := accounts.Actor{UserID: models.CurrentUser(r).ID, Role: role}
	svc := services.From(r)
	err = svc.Accounts.UnlinkAccount(r, orgID, actor, id, svc.Linking.Cancel)
	if errors.Is(err, accounts.ErrLinkedAccountNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Disconnected.")

	return web.RedirectRoute("apps")
}

// isApp reports whether people can sign in to the provider here.
func isApp(provider catalog.Provider) bool { return provider.UsesAccount() && provider.OwnKeyAllowed() }

func show(account accounts.LinkedAccount, tools *catalog.Catalog) listedAccount {
	name := account.ProviderID
	if provider, ok := tools.Provider(account.ProviderID); ok {
		name = provider.Name
	}

	return listedAccount{
		ID: account.ID, AppName: name, OwnerName: account.UserName, Label: account.Label, State: account.State,
		KeyIDs: append([]int64{}, account.KeyIDs...), SendOutKeyIDs: append([]int64{}, account.SendOutKeyIDs...),
		CreatedAt: account.CreatedAt, LastUsedAt: account.LastUsedAt,
	}
}

func ownKeys(keys []accounts.Key, userID int64) []listedKey {
	own := []listedKey{}
	for _, key := range keys {
		if key.RevokedAt == nil && key.CreatedBy != nil && *key.CreatedBy == userID {
			own = append(own, listedKey{ID: key.ID, Name: key.Name, Kind: key.Kind})
		}
	}
	slices.SortStableFunc(own, func(a, b listedKey) int { return cmp.Compare(a.Kind, b.Kind) }) // Apps first.

	return own
}
