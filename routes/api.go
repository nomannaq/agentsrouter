package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// API holds the endpoints for agents, under /v1. api/openapi.yaml is their
// public contract: change both together.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/health", health)
}

func health(*web.Request) *web.Response {
	return web.JSON(map[string]string{"status": "ok"})
}
