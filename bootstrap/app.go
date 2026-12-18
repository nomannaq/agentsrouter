package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Register:  register,
		Configure: configure,
		Routes: laravel.Routes{
			Web:       routes.Web,
			API:       routes.API,
			APIPrefix: "/v1",
			Health:    "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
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

// register adds the development mailer. An empty MAILPIT_ADDR uses the
// Mailpit compose service on this machine.
func register(app *laravel.Registrar) error {
	app.Mailer("mailpit", mails.Mailpit{
		Addr: app.Env().String("MAILPIT_ADDR", "127.0.0.1:1025"),
	})

	return nil
}

// configure adds the owner connection. It exists only for
// `laravel migrate --database owner`; application code never uses it.
func configure(cfg *config.Config, env *config.Env) {
	if cfg.Database.Connections == nil {
		cfg.Database.Connections = map[string]config.Connection{}
	}
	cfg.Database.Connections["owner"] = config.Connection{
		URL:            env.String("DB_OWNER_URL"),
		MaxConnections: 2,
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"user":   nil,
	}
	if user := models.CurrentUser(r); user != nil {
		props["user"] = map[string]string{"name": user.Name, "email": user.Email}
	}

	return props, nil
}
