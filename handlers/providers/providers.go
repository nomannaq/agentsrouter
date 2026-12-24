// Package providers saves and changes the keys an org has for providers. The
// Tools page lists them.
package providers

import (
	"cmp"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/jobs"
	"app/models"
	"app/policies"
	"app/services"
)

// Key is what the dashboard shows of a saved provider key: never the key itself.
type Key struct {
	ID           int64                     `json:"id"`
	ProviderID   string                    `json:"provider_id"`
	ProviderName string                    `json:"provider_name"`
	Hint         string                    `json:"hint"`
	State        accounts.ProviderKeyState `json:"state"`
	CreatedAt    time.Time                 `json:"created_at"`
	UpdatedAt    time.Time                 `json:"updated_at"`
	LastUsedAt   *time.Time                `json:"last_used_at"`
	VerifiedAt   *time.Time                `json:"verified_at"`
	// Checking says the provider's key check is probably still running, so the page polls.
	Checking bool `json:"checking"`
}

// checkWindow covers the job's first attempt and first retry.
const checkWindow = 2 * time.Minute

type storeKey struct {
	ProviderID string `json:"provider_id"`
	Key        string `json:"key"`
}

func (f *storeKey) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProviderID, rule.Required, rule.Max(100)),
		rule.Field(&f.Key, rule.Required, rule.Max(4096)),
	)
}

type updateKey struct {
	Enabled *bool `json:"enabled"`
}

func (f *updateKey) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Enabled, rule.Required))
}

// NoStore applies to credential management responses, including failed submissions.
type NoStore struct{}

func (NoStore) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r).WithHeader("Cache-Control", "no-store")
}

// ListKeys returns what the Tools page shows of the saved keys, including those
// of providers that left the catalog, so people can still delete them.
func ListKeys(r *web.Request, rows []accounts.ProviderKey) []Key {
	now := date.Now(r)
	keys := make([]Key, 0, len(rows))
	for _, row := range rows {
		name := row.ProviderID
		checking := false
		if provider, ok := services.From(r).Catalog.Provider(row.ProviderID); ok {
			name = provider.Name
			checking = Checking(provider, row, now)
		}
		keys = append(keys, Key{
			ID:           row.ID,
			ProviderID:   row.ProviderID,
			ProviderName: name,
			Hint:         row.Hint,
			State:        row.State,
			CreatedAt:    row.CreatedAt,
			UpdatedAt:    row.UpdatedAt,
			LastUsedAt:   row.LastUsedAt,
			VerifiedAt:   row.VerifiedAt,
			Checking:     checking,
		})
	}

	return keys
}

// Checking reports whether the provider's check of a saved key is probably still running.
func Checking(provider catalog.Provider, key accounts.ProviderKey, now time.Time) bool {
	return provider.KeyCheck != nil && key.State == accounts.ProviderKeyUnverified && now.Sub(key.UpdatedAt) < checkWindow
}

// Store saves a provider key and returns to the page the form was on, because
// people connect a provider from any tool too.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageProviderKeys()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[storeKey]()
	if err != nil {
		return web.Fail(err)
	}

	orgID, role := orgs.Current(r)
	actor := accounts.Actor{UserID: models.CurrentUser(r).ID, Role: role}
	svc := services.From(r)
	key := []byte(form.Key)
	defer clear(key)
	if provider, ok := svc.Catalog.Provider(form.ProviderID); ok && !provider.Auth.ValidKey(key) {
		return web.Invalid("key", cmp.Or(provider.KeyHint, "Enter a key in the format required by the provider."))
	}
	id, err := svc.Accounts.PutProviderKey(r, orgID, actor, form.ProviderID, key)
	if err == nil {
		verify(r, orgID, id)
	}
	switch {
	case errors.Is(err, accounts.ErrProviderNotAllowed):
		return web.Invalid("provider_id", "This provider doesn't accept your own key yet.")
	case errors.Is(err, accounts.ErrInvalidProviderKey):
		return web.Invalid("key", "Paste the key exactly as the provider shows it, without spaces.")
	case err == nil:
		inertia.Flash(r, "status", "Key saved.")
		return web.Back()
	default:
		return finish(r, err, "")
	}
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageProviderKeys()); err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[updateKey]()
	if err != nil {
		return web.Fail(err)
	}

	orgID, role := orgs.Current(r)
	actor := accounts.Actor{UserID: models.CurrentUser(r).ID, Role: role}
	svc := services.From(r).Accounts
	if *form.Enabled {
		err := svc.EnableProviderKey(r, orgID, actor, id)
		if err == nil {
			verify(r, orgID, id)
		}
		return finish(r, err, "Key enabled.")
	}
	return finish(r, svc.DisableProviderKey(r, orgID, actor, id), "Key disabled.")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageProviderKeys()); err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	orgID, role := orgs.Current(r)
	actor := accounts.Actor{UserID: models.CurrentUser(r).ID, Role: role}
	err = services.From(r).Accounts.DeleteProviderKey(r, orgID, actor, id)
	return finish(r, err, "Key deleted.")
}

// verify queues the provider's check of the key. If queueing fails the key
// stays unverified, which is still usable, so the save still succeeds.
func verify(r *web.Request, orgID, id int64) {
	if _, err := queue.Dispatch(r, jobs.VerifyProviderKey{OrgID: orgID, ProviderKeyID: id}); err != nil {
		slog.WarnContext(r, "queue provider key check", "org_id", orgID, "provider_key_id", id, "error", err)
	}
}

func finish(r *web.Request, err error, status string) *web.Response {
	switch {
	case errors.Is(err, accounts.ErrProviderKeyNotFound):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, accounts.ErrRoleTooHigh):
		return web.Abort(http.StatusForbidden)
	case errors.Is(err, accounts.ErrProviderKeyTransition):
		inertia.Flash(r, "error", "Couldn't change this key. Check its current status and try again.")
	case err != nil:
		return web.Fail(err)
	default:
		inertia.Flash(r, "status", status)
	}

	return web.Back()
}
