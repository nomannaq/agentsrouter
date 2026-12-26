// Package keys lists, creates, limits, disables and deletes the current org's API keys.
package keys

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/agents"
	"app/handlers/api"
	"app/handlers/keyrules"
	"app/handlers/orgs"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/models"
	"app/policies"
	"app/services"
)

// listedKey is one row of the keys table. It has no hash.
type listedKey struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	DisplayPrefix string    `json:"display_prefix"`
	CreatedAt     time.Time `json:"created_at"`
	// CreatedByName is nil when that person's account was deleted.
	CreatedByName *string            `json:"created_by_name"`
	LastUsedAt    *time.Time         `json:"last_used_at"`
	Status        accounts.KeyStatus `json:"status"`
	// ExpiresAt is nil for a key that works until someone stops it.
	ExpiresAt *time.Time `json:"expires_at"`
	// Only holds the kinds of tools it may use. Empty means every tool: Inertia
	// sends nil as [], and a choice is never empty.
	Only []catalog.Category `json:"only"`
	// Addresses holds where it may be used from. Empty means anywhere, as above.
	Addresses []string `json:"addresses"`
	// Sites holds the only sites it may send data to. Empty means every site, as above.
	Sites []string `json:"sites"`
}

// Never and on are what a form sends about the end of a key. Saying which one it
// is keeps a missing date from meaning never.
const (
	never = "never"
	on    = "on"
)

// issuedKey is a key just created. Key is the secret, and this response is the only place it is sent.
type issuedKey struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Key  string `json:"key"`
}

type createKey struct {
	Name string `json:"name"`
	// Without a choice, as in onboarding, the key can use every tool.
	Tools      string             `json:"tools"`
	Categories []catalog.Category `json:"categories"`
	// Without a choice it can be used from anywhere.
	From      string `json:"from"`
	Addresses string `json:"addresses"`
	// Without a choice it can send data to every site.
	Reach string `json:"reach"`
	Sites string `json:"sites"`
	// Without a choice it never expires.
	Expires   string     `json:"expires"`
	ExpiresAt *time.Time `json:"expires_at"`
}

func (f *createKey) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Tools, rule.In(keyrules.Every, keyrules.Chosen)),
		rule.Field(&f.Categories, rule.Max(100)),
		rule.Field(&f.From, rule.In(keyrules.Anywhere, keyrules.Listed)),
		rule.Field(&f.Addresses, rule.Max(2000)),
		rule.Field(&f.Reach, rule.In(keyrules.Anywhere, keyrules.Listed)),
		rule.Field(&f.Sites, rule.Max(keyrules.MaxTypedSites)),
		rule.Field(&f.Expires, rule.In(never, on)),
	)
}

type switchKey struct {
	Enabled *bool `json:"enabled"`
}

func (f *switchKey) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Enabled, rule.Required))
}

type updateKey struct {
	From      string `json:"from"`
	Addresses string `json:"addresses"`
}

func (f *updateKey) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.From, rule.Required, rule.In(keyrules.Anywhere, keyrules.Listed)),
		rule.Field(&f.Addresses, rule.Max(2000)),
	)
}

// invalidAddresses tells someone why their list wasn't saved.
func invalidAddresses(err *accounts.AddressError) *web.Response {
	if err.Entry == "" {
		return web.Invalid("addresses", fmt.Sprintf("Enter 1 to %d addresses.", accounts.MaxAddresses))
	}

	return web.Invalid("addresses", fmt.Sprintf("“%s” isn't a public IP address or range. The widest ranges are /%d for IPv4 and /%d for IPv6.",
		err.Entry, accounts.WidestIPv4, accounts.WidestIPv6))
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

// Onboarding is the optional last step after creating an org: connect an app,
// or create an API key. Someone who may do neither goes to the dashboard.
func Onboarding(r *web.Request) *web.Response {
	can, err := auth.Can(r, policies.ManageKeys())
	if err != nil {
		return web.Fail(err)
	}
	if !can {
		return web.RedirectRoute("dashboard")
	}

	props, err := agents.Props(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("onboarding/Key", props)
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

	if form.From == "" && form.Addresses != "" {
		return nil, web.Invalid("from", "Say whether the key may be used from anywhere or only from these addresses.")
	}
	if form.Reach == "" && form.Sites != "" {
		return nil, web.Invalid("reach", "Say whether the key may send data to every site or only to these.")
	}
	if (form.Expires == on) != (form.ExpiresAt != nil) || (form.ExpiresAt != nil && !form.ExpiresAt.After(date.Now(r))) {
		return nil, web.Invalid("expires_at", "Choose a date in the future.")
	}

	orgID, _ := orgs.Current(r)
	secret, id, err := services.From(r).Accounts.CreateKey(r, orgID, models.CurrentUser(r).ID, form.Name, form.ExpiresAt,
		accounts.OnlyTools(keyrules.Only(form.Tools, form.Categories)),
		accounts.OnlyFrom(keyrules.Typed(form.From, form.Addresses)),
		accounts.OnlySites(keyrules.Typed(form.Reach, form.Sites)))
	if errors.Is(err, accounts.ErrNotMember) {
		return nil, web.Abort(http.StatusNotFound) // Removed since the request began.
	}
	if errors.Is(err, accounts.ErrInvalidCategories) {
		return nil, web.Invalid("categories", keyrules.NoneChosen)
	}
	if invalid, ok := errors.AsType[*accounts.AddressError](err); ok {
		return nil, invalidAddresses(invalid)
	}
	if invalid, ok := errors.AsType[*accounts.SiteEntryError](err); ok {
		return nil, keyrules.InvalidSites(invalid)
	}
	if err != nil {
		return nil, web.Fail(err)
	}

	return &issuedKey{ID: id, Name: form.Name, Key: secret}, nil
}

// Update changes where a key may be used from. Which tools it may use is
// keyrules.Update, and with which sites keyrules.UpdateSites, because agents have those too.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageKeys()); err != nil {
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

	orgID, _ := orgs.Current(r)
	err = services.From(r).Accounts.LimitKeyAddresses(r, orgID, models.CurrentUser(r).ID, id, keyrules.Typed(form.From, form.Addresses))
	if errors.Is(err, accounts.ErrKeyNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if invalid, ok := errors.AsType[*accounts.AddressError](err); ok {
		return invalidAddresses(invalid)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Saved.")

	return web.RedirectRoute("keys")
}

// Switch turns a key off, or on again.
func Switch(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageKeys()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[switchKey]()
	if err != nil {
		return web.Fail(err)
	}

	orgID, _ := orgs.Current(r)
	turn, status := services.From(r).Accounts.DisableKey, "Key disabled."
	if *form.Enabled {
		turn, status = services.From(r).Accounts.EnableKey, "Key enabled."
	}
	err = turn(r, orgID, models.CurrentUser(r).ID, id)
	switch {
	case errors.Is(err, accounts.ErrKeyNotFound):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, accounts.ErrInvalidTransition):
		inertia.Flash(r, "error", "This key has expired. Create a new one.")
	case err != nil:
		return web.Fail(err)
	default:
		inertia.Flash(r, "status", status)
	}

	return web.Back()
}

// Destroy deletes a key for people. Its row stays, for Activity and the audit log.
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

	inertia.Flash(r, "status", "Key deleted.")

	return web.Back() // To API keys or Security.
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
		"keys":       listKeys(rows, date.Now(r)),
		"can_manage": can,
		"categories": keyrules.Categories(),
	}
	if issued != nil {
		props["new_key"] = issued
	}

	return inertia.Render("Keys", props)
}

func listKeys(rows []accounts.Key, now time.Time) []listedKey {
	shown := make([]listedKey, 0, len(rows))
	for _, row := range rows {
		if row.Kind != accounts.KindKey || row.RevokedAt != nil {
			continue
		}
		shown = append(shown, listedKey{
			ID:            row.ID,
			Name:          row.Name,
			DisplayPrefix: row.DisplayPrefix,
			CreatedAt:     row.CreatedAt,
			CreatedByName: row.CreatedByName,
			LastUsedAt:    row.LastUsedAt,
			Status:        row.Status(now),
			ExpiresAt:     row.ExpiresAt,
			Only:          row.Only,
			Addresses:     row.Addresses,
			Sites:         row.Sites,
		})
	}

	return shown
}
