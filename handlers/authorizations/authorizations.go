// Package authorizations is the page where someone allows an app, such as
// Claude or ChatGPT, to use one of their workspaces. It is the only part of
// OAuth that people see; the endpoints for the app are in handlers/api/oauth.
package authorizations

import (
	"errors"
	"log/slog"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/orgs"
	"app/internal/accounts"
	"app/internal/oauth"
	"app/models"
	"app/policies"
	"app/services"
)

const (
	returnKey  = "authorization.return"
	returnPath = "/oauth/authorize?"
)

type workspace struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	CanConnect bool   `json:"can_connect"`
}

type app struct {
	Name string `json:"name"`
	// Host is where the app's details are, which it can't make up, unlike its name.
	Host       string `json:"host"`
	ReturnHost string `json:"return_host"`
	// Local means the answer goes to a program on this computer.
	Local bool `json:"local"`
}

// problem is why the page can't offer to connect the app. ReturnURL tells the
// app, and is empty when we don't know that it is the app's own.
type problem struct {
	Message   string `json:"message"`
	ReturnURL string `json:"return_url"`
}

type allow struct {
	Workspace int64 `json:"workspace"`
}

func (f *allow) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Workspace, rule.Required, rule.Min(1)))
}

// Create asks whether the app may use a workspace. Someone without a workspace
// makes one first and comes back.
func Create(r *web.Request) *web.Response {
	request, refused := check(r)
	if refused != nil {
		return refused
	}
	workspaces, err := listWorkspaces(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(workspaces) == 0 {
		r.Session().Put(returnKey, returnPath+r.URL.RawQuery)

		return web.RedirectRoute("onboarding")
	}

	return render(inertia.Props{
		"app": app{
			Name: request.Client.Name, Host: request.Client.Host,
			ReturnHost: request.ReturnHost(), Local: request.Local(),
		},
		"workspaces": workspaces,
		"suggested":  suggest(workspaces, orgs.Selected(r)),
		"deny_url":   request.Refused(api.Issuer(r), &oauth.Error{Code: oauth.CodeAccessDenied, Description: "The person said no."}),
	})
}

// Store allows the app and sends the person back to it with a code. The request
// is still in the address and is checked again, because the page could have
// been changed or open for days.
func Store(r *web.Request) *web.Response {
	request, refused := check(r)
	if refused != nil {
		return refused
	}
	form, err := r.Validate[allow]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	svc := services.From(r).Accounts
	role, err := svc.Role(r, form.Workspace, user.ID)
	if errors.Is(err, accounts.ErrNotMember) {
		return web.Invalid("workspace", "You are no longer in this workspace.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ConnectApps(role)); err != nil {
		return web.Fail(err)
	}

	code, err := svc.ConnectApp(r, form.Workspace, user.ID, accounts.AppSignIn{
		ClientID: request.Client.ID, Name: request.Client.Name,
		RedirectURI: request.RedirectURI, CodeChallenge: request.CodeChallenge,
	})
	if errors.Is(err, accounts.ErrNotMember) {
		return web.Invalid("workspace", "You are no longer in this workspace.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Location(request.Allowed(api.Issuer(r), code)).WithHeader("Cache-Control", "no-store")
}

// PullReturn takes the request of the app that someone was connecting before
// they had a workspace. Anything else in the session is dropped.
func PullReturn(r *web.Request) (string, bool) {
	path, ok := r.Session().Pull[string](returnKey)

	return path, ok && strings.HasPrefix(path, returnPath)
}

// check returns the app's request, or the page to show instead.
func check(r *web.Request) (oauth.Authorization, *web.Response) {
	resource, err := api.URL(r, "api.mcp")
	if err != nil {
		return oauth.Authorization{}, web.Fail(err)
	}
	request, err := services.From(r).OAuth.Authorize(r, r.URL.Query(), resource)
	if err == nil {
		return request, nil
	}
	refusal, ok := oauth.AsError(err)
	if !ok {
		return oauth.Authorization{}, web.Fail(err)
	}
	slog.InfoContext(r, "app sign-in refused", "code", refusal.Code, "error", err)

	// Not sent back on its own: a link could otherwise use us to send people
	// anywhere, because anyone can publish an app's details.
	shown := problem{Message: refusal.Description}
	if request.RedirectURI != "" {
		shown.ReturnURL = request.Refused(api.Issuer(r), refusal)
	}

	return oauth.Authorization{}, render(inertia.Props{"problem": shown})
}

// render never lets another site show the page in a frame, where it could trick
// someone into clicking Allow.
func render(props inertia.Props) *web.Response {
	return inertia.Render("Authorize", props).
		WithHeader("Cache-Control", "no-store").
		WithHeader("X-Frame-Options", "DENY").
		WithHeader("Content-Security-Policy", "frame-ancestors 'none'")
}

func listWorkspaces(r *web.Request) ([]workspace, error) {
	rows, err := services.From(r).Accounts.Orgs(r, models.CurrentUser(r).ID)
	if err != nil {
		return nil, err
	}

	listed := make([]workspace, 0, len(rows))
	for _, row := range rows {
		can, err := auth.Can(r, policies.ConnectApps(row.Role))
		if err != nil {
			return nil, err
		}
		listed = append(listed, workspace{ID: row.ID, Name: row.Name, CanConnect: can})
	}

	return listed, nil
}

// suggest picks the workspace the person last used, if apps may use it, or the
// first one they may. 0 means none.
func suggest(workspaces []workspace, last int64) int64 {
	var first int64
	for _, w := range workspaces {
		if !w.CanConnect {
			continue
		}
		if w.ID == last {
			return last
		}
		if first == 0 {
			first = w.ID
		}
	}

	return first
}
