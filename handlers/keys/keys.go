// Package keys lists, creates and revokes the current org's API keys.
package keys

import (
	"errors"
	"net/http"
	"net/url"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/orgs"
	"app/internal/accounts"
	"app/models"
	"app/policies"
	"app/services"
)

// listedKey is one row of the keys table. It has no hash.
type listedKey struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	DisplayPrefix string     `json:"display_prefix"`
	CreatedAt     time.Time  `json:"created_at"`
	LastUsedAt    *time.Time `json:"last_used_at"`
	RevokedAt     *time.Time `json:"revoked_at"`
}

// listedApp is one row of the connected apps table.
type listedApp struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Host is where the app is from. It can't be made up, unlike the name.
	Host       string     `json:"host"`
	OwnerName  *string    `json:"owner_name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

// issuedKey is a key just created. Key is the secret, and this response is the only place it is sent.
type issuedKey struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Key  string `json:"key"`
}

type createKey struct {
	Name string `json:"name"`
}

func (f *createKey) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

func Index(r *web.Request) *web.Response {
	return render(r, nil)
}

func Store(r *web.Request) *web.Response {
	issued, fail := create(r)
	if fail != nil {
		return fail
	}

	// A flash would store the key in the sessions table. Rendering keeps it in this one response only.
	return render(r, issued).WithHeader("Cache-Control", "no-store")
}

// Onboarding is the optional key step, the last one after creating an org.
// Someone who can't create keys goes to the dashboard.
func Onboarding(r *web.Request) *web.Response {
	can, err := auth.Can(r, policies.ManageKeys())
	if err != nil {
		return web.Fail(err)
	}
	if !can {
		return web.RedirectRoute("dashboard")
	}

	return inertia.Render("onboarding/Key", inertia.Props{})
}

// StoreOnboarding is Store for the onboarding step: it shows the new key on that
// step's page, with the API's URL for a first call.
func StoreOnboarding(r *web.Request) *web.Response {
	issued, fail := create(r)
	if fail != nil {
		return fail
	}
	keyURL, err := api.URL(r, "api.key")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("onboarding/Key", inertia.Props{"new_key": issued, "key_url": keyURL}).WithHeader("Cache-Control", "no-store")
}

// create returns the new key, or the response to send instead.
func create(r *web.Request) (*issuedKey, *web.Response) {
	if err := auth.Authorize(r, policies.ManageKeys()); err != nil {
		return nil, web.Fail(err)
	}

	form, err := r.Validate[createKey]()
	if err != nil {
		return nil, web.Fail(err)
	}

	orgID, _ := orgs.Current(r)
	secret, id, err := services.From(r).Accounts.CreateKey(r, orgID, models.CurrentUser(r).ID, form.Name, nil)
	if errors.Is(err, accounts.ErrNotMember) {
		return nil, web.Abort(http.StatusNotFound) // Removed since the request began.
	}
	if err != nil {
		return nil, web.Fail(err)
	}

	return &issuedKey{ID: id, Name: form.Name, Key: secret}, nil
}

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

	inertia.Flash(r, "status", "Key revoked.")

	return web.RedirectRoute("keys")
}

func render(r *web.Request, issued *issuedKey) *web.Response {
	orgID, _ := orgs.Current(r)
	rows, err := services.From(r).Accounts.Keys(r, orgID)
	if err != nil {
		return web.Fail(err)
	}

	can, err := auth.Can(r, policies.ManageKeys())
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"keys":       listKeys(rows),
		"apps":       listApps(rows),
		"can_manage": can,
	}
	if issued != nil {
		props["new_key"] = issued
	}

	return inertia.Render("Keys", props)
}

func listKeys(rows []accounts.Key) []listedKey {
	listed := make([]listedKey, 0, len(rows))
	for _, row := range rows {
		if row.Kind != accounts.KindKey {
			continue
		}
		listed = append(listed, listedKey{
			ID:            row.ID,
			Name:          row.Name,
			DisplayPrefix: row.DisplayPrefix,
			CreatedAt:     row.CreatedAt,
			LastUsedAt:    row.LastUsedAt,
			RevokedAt:     row.RevokedAt,
		})
	}

	return listed
}

// listApps returns the apps that are connected now. The audit log has the others.
func listApps(rows []accounts.Key) []listedApp {
	listed := []listedApp{}
	for _, row := range rows {
		if row.Kind != accounts.KindApp || row.RevokedAt != nil {
			continue
		}
		listed = append(listed, listedApp{
			ID: row.ID, Name: row.Name, Host: appHost(row.ClientID), OwnerName: row.CreatedByName,
			CreatedAt: row.CreatedAt, LastUsedAt: row.LastUsedAt,
		})
	}

	return listed
}

func appHost(clientID *string) string {
	if clientID == nil {
		return ""
	}
	address, err := url.Parse(*clientID)
	if err != nil {
		return ""
	}

	return address.Host
}
