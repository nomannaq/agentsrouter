// Package keys lists, creates and revokes the current org's API keys.
package keys

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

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
	if err := auth.Authorize(r, policies.ManageKeys()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[createKey]()
	if err != nil {
		return web.Fail(err)
	}

	orgID, _ := orgs.Current(r)
	secret, id, err := services.From(r).Accounts.CreateKey(r, orgID, models.CurrentUser(r).ID, form.Name, nil)
	if err != nil {
		return web.Fail(err)
	}

	// A flash would store the key in the sessions table. Rendering keeps it in this one response only.
	return render(r, &issuedKey{ID: id, Name: form.Name, Key: secret}).WithHeader("Cache-Control", "no-store")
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
