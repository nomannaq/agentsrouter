package apps

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/orgs"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/models"
	"app/policies"
	"app/services"
)

const (
	attemptKey = "app_sign_in"
	attemptAge = 10 * time.Minute
)

// attempt is a sign-in someone started at an app. It lives in their login
// session and is taken out when they come back, so it works once, and only for
// the person and workspace that started it.
type attempt struct {
	ProviderID string    `json:"provider_id"`
	UserID     int64     `json:"user_id"`
	OrgID      int64     `json:"org_id"`
	State      string    `json:"state"`
	Verifier   string    `json:"verifier"`
	StartedAt  time.Time `json:"started_at"`
}

// Store sends the person to the app to sign in and allow us.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageKeys()); err != nil {
		return web.Fail(err)
	}
	provider, ok := findApp(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	orgID, _ := orgs.Current(r)
	started := attempt{
		ProviderID: provider.ID, UserID: models.CurrentUser(r).ID, OrgID: orgID,
		State: rand.Text(), Verifier: rand.Text() + rand.Text(), StartedAt: date.Now(r),
	}
	address, err := services.From(r).Linking.SignInURL(provider.ID, returnURL(r, provider.ID), started.State, started.Verifier)
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Put(attemptKey, started)

	return inertia.Location(address).WithHeader("Cache-Control", "no-store")
}

// Callback is where the app sends the person back to, with a code we trade for access.
func Callback(r *web.Request) *web.Response {
	provider, ok := findApp(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	started, ok := r.Session().Pull[attempt](attemptKey)
	if !ok || !started.matches(r, provider.ID) {
		return back(r, "error", "That sign-in has ended. Start it again from here.")
	}
	code := r.URL.Query().Get("code")
	if code == "" { // They pressed cancel, or the app refused.
		return back(r, "error", provider.Name+" wasn't connected.")
	}

	svc := services.From(r)
	tokens, label, err := svc.Linking.Exchange(r, provider.ID, code, started.Verifier, returnURL(r, provider.ID))
	if err != nil {
		slog.WarnContext(r, "sign in to app", "org_id", started.OrgID, "provider_id", provider.ID, "error", err)
		return back(r, "error", provider.Name+" couldn't confirm the sign-in. Try again.")
	}
	defer clear(tokens.Access)
	defer clear(tokens.Refresh)
	_, role := orgs.Current(r)
	actor := accounts.Actor{UserID: started.UserID, Role: role}
	err = svc.Accounts.LinkAccount(r, started.OrgID, actor, provider.ID, label, accounts.AccountTokens(tokens))
	if errors.Is(err, accounts.ErrRoleTooHigh) || errors.Is(err, accounts.ErrNotMember) {
		return web.Abort(http.StatusForbidden)
	}
	if err != nil {
		return web.Fail(err)
	}

	return back(r, "status", provider.Name+" is connected. Now choose which of your agents and keys may use it.")
}

func (a attempt) matches(r *web.Request, providerID string) bool {
	orgID, _ := orgs.Current(r)
	state := r.URL.Query().Get("state")

	return a.ProviderID == providerID && a.OrgID == orgID && a.UserID == models.CurrentUser(r).ID &&
		date.Now(r).Sub(a.StartedAt) < attemptAge &&
		subtle.ConstantTimeCompare([]byte(a.State), []byte(state)) == 1
}

func findApp(r *web.Request) (catalog.Provider, bool) {
	provider, ok := services.From(r).Catalog.Provider(r.PathValue("provider"))

	return provider, ok && isApp(provider)
}

// returnURL is Callback's address. The app compares it with the one we registered there.
func returnURL(r *web.Request, providerID string) string {
	return api.Issuer(r) + "/tools/apps/" + providerID + "/callback"
}

func back(r *web.Request, kind, message string) *web.Response {
	inertia.Flash(r, kind, message)

	return web.RedirectRoute("apps")
}
