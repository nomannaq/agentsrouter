package routes

import (
	"time"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/api/keys"
	"app/handlers/api/tools"
)

// API holds the endpoints for agents, under /v1. api/openapi.yaml is their
// public contract: change both together.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/health", health)

	route.Middleware(api.Key{}).Group(func(route *routing.Router) {
		route.Get("/key", keys.Show).Name("api.key")
		route.Post("/tools/{provider}/{tool}", tools.Call).Middleware(web.MiddlewareFunc(tools.RawInput)).
			Name("api.tools.call").Timeout(2*time.Minute + 15*time.Second)
	})
}

func health(*web.Request) *web.Response {
	return web.JSON(map[string]string{"status": "ok"})
}
