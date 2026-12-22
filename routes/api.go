package routes

import (
	"time"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/api/keys"
	"app/handlers/api/mcp"
	"app/handlers/api/tools"
)

// ToolCallTimeout is the longest a tool call can take: the catalog's longest
// tool timeout, plus our own work around it.
const ToolCallTimeout = 2*time.Minute + 15*time.Second

// API holds the endpoints for agents, under /v1. api/openapi.yaml is their
// public contract: change both together. MCP isn't in it, because an MCP server
// describes itself to its clients.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/health", health)

	route.Middleware(api.Key{}).Group(func(route *routing.Router) {
		route.Get("/key", keys.Show).Name("api.key")
		route.Get("/tools", tools.Index).Name("api.tools.index")
		route.Get("/tools/{provider}/{tool}", tools.Show).Name("api.tools.show")
		route.Post("/tools/{provider}/{tool}", tools.Call).Middleware(web.MiddlewareFunc(tools.RawInput)).
			Name("api.tools.call").Timeout(ToolCallTimeout)
		// Every method, so that the ones MCP dropped get a 405 and not a 404.
		route.Handle("/mcp", mcp.Handler(ToolCallTimeout)).Name("api.mcp")
	})
}

func health(*web.Request) *web.Response {
	return web.JSON(map[string]string{"status": "ok"})
}
