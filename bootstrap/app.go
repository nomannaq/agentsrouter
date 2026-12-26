package bootstrap

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/handlers/orgs"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	// Middleware gets no env, so Configure, which runs first, reads the list.
	var proxies []string
	var apiURL string

	return laravel.Options{
		Register: register,
		Configure: func(cfg *config.Config, env *config.Env) {
			configure(cfg, env)
			proxies = env.List("TRUSTED_PROXIES")
			apiURL = env.String("API_URL")
		},
		Routes: laravel.Routes{
			Web:       routes.Web,
			API:       routes.API,
			Bare:      routes.OAuth,
			APIPrefix: "/v1",
			Health:    "/up",
		},
		// Treat the key field for a provider key like a password on validation and binding.
		Errors: web.Errors{DontFlash: []string{"key"}},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Every proxy in front of the app, so r.IP() is the visitor and not a
			// Cloudflare edge. Empty keeps Laravel's default: none, or "*" on
			// Laravel Cloud, which reports the CDN's address behind a CDN.
			if len(proxies) > 0 {
				m.Proxies = proxies
			}
			if hosts := trustedHosts(cfg.App.URL, apiURL); len(hosts) > 0 {
				m.Global.Replace(middleware.TrustHosts{Hosts: hosts})
			}
			m.Global.Replace(middleware.TrimStrings{Except: []string{"key"}})
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands: commands.All,
		Schedule: commands.Schedule,
		Jobs:     jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// trustedHosts lists the dashboard's host and the API's. Laravel alone trusts
// only APP_URL's host and its subdomains, and would refuse api.example.com next
// to app.example.com. Without an API_URL that default is right.
func trustedHosts(appURL, apiURL string) []string {
	if apiURL == "" {
		return nil
	}
	var hosts []string
	for _, address := range []string{appURL, apiURL} {
		parsed, err := url.Parse(address)
		if err != nil || parsed.Hostname() == "" {
			panic("APP_URL and API_URL must be web addresses, such as https://app.example.com")
		}
		host := strings.ToLower(parsed.Hostname())
		hosts = append(hosts, host, "*."+host)
	}

	return hosts
}

// register adds the development mailer. An empty MAILPIT_ADDR uses the
// Mailpit compose service on this machine.
func register(app *laravel.Registrar) error {
	app.Mailer("mailpit", mails.Mailpit{
		Addr: app.Env().String("MAILPIT_ADDR", "127.0.0.1:1025"),
	})

	return nil
}

// configure adds the owner connection, which exists only for
// `laravel migrate --database owner` (application code never uses it), and lets
// running calls finish when the server stops.
func configure(cfg *config.Config, env *config.Env) {
	if env.String("SERVER_SHUTDOWN_TIMEOUT") == "" {
		cfg.Server.ShutdownTimeout = routes.ToolCallTimeout + 5*time.Second
	}
	if cfg.Database.Connections == nil {
		cfg.Database.Connections = map[string]config.Connection{}
	}
	cfg.Database.Connections["owner"] = config.Connection{
		URL:            env.String("DB_OWNER_URL"),
		MaxConnections: 2,
	}
}

type sharedOrg struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"user":   nil,
		// Lazy runs when the page renders, after orgs.Member has set the org.
		// A request that never went through it has no org, and these stay null.
		"orgs":           inertia.Lazy(sharedOrgs),
		"current_org_id": inertia.Lazy(sharedOrgID),
		"linked_workspace": inertia.Lazy(func(ctx context.Context) (any, error) {
			return linkedWorkspace(ctx, r.URL.Query().Get("workspace"))
		}),
	}
	if user := models.CurrentUser(r); user != nil {
		props["user"] = map[string]string{"name": user.Name, "email": user.Email}
	}

	return props, nil
}

func sharedOrgs(ctx context.Context) (any, error) {
	orgID, _ := orgs.Current(ctx)
	if orgID == 0 {
		return nil, nil
	}
	user := models.CurrentUser(ctx)
	if user == nil {
		return nil, nil
	}

	rows, err := services.From(ctx).Accounts.Orgs(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	listed := make([]sharedOrg, 0, len(rows))
	for _, row := range rows {
		listed = append(listed, sharedOrg{ID: row.ID, Name: row.Name, Role: string(row.Role)})
	}

	return listed, nil
}

// linkedWorkspace is the workspace named in a link that an agent gave the person,
// or nil when they are in it already. The layout asks before switching: a change
// in the wrong workspace wouldn't help the agent. It has no ID and name when the
// person isn't in that workspace.
func linkedWorkspace(ctx context.Context, id string) (any, error) {
	current, _ := orgs.Current(ctx)
	if current == 0 || id == "" || id == strconv.FormatInt(current, 10) {
		return nil, nil
	}
	listed, err := sharedOrgs(ctx)
	if err != nil {
		return nil, err
	}
	rows, _ := listed.([]sharedOrg)
	for _, row := range rows {
		if strconv.FormatInt(row.ID, 10) == id {
			return row, nil
		}
	}

	return sharedOrg{}, nil
}

func sharedOrgID(ctx context.Context) (any, error) {
	orgID, _ := orgs.Current(ctx)
	if orgID == 0 {
		return nil, nil
	}

	return orgID, nil
}
