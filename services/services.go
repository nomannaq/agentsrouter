package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/internal/catalog"
)

type Services struct {
	Catalog *catalog.Catalog
}

func New(env *config.Env, app *laravel.App) Services {
	tools, err := catalog.Load()
	if err != nil {
		// The files are embedded, so this is a broken build, not bad config.
		panic(err)
	}

	return Services{Catalog: tools}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
