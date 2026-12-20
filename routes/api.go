package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/api/keys"
)

// API holds the endpoints for agents, under /v1. api/openapi.yaml is their
// public contract: change both together.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/health", health)

	route.Middleware(api.Key{}).Group(func(route *routing.Router) {
		route.Get("/key", keys.Show).Name("api.key")
	})
}

func health(*web.Request) *web.Response {
	return web.JSON(map[string]string{"status": "ok"})
}
