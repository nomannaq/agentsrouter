package routes

import (
	"time"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/api/keys"
	"app/handlers/api/mcp"
	"app/handlers/api/oauth"
	"app/handlers/api/tools"
)

// ToolCallTimeout is the longest a tool call can take: the catalog's longest
// tool timeout, plus our own work around it.
const ToolCallTimeout = 2*time.Minute + 20*time.Second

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
	})

	route.Middleware(api.Key{Apps: true}).Group(func(route *routing.Router) {
		// Every method, so that the ones MCP dropped get a 405 and not a 404.
		route.Handle("/mcp", mcp.Handler(ToolCallTimeout)).Name("api.mcp")
	})
}

// OAuth holds the endpoints that apps use to sign people in. Their paths have
// no /v1: OAuth fixes where the first two are, and points to the rest. The page
// where someone allows an app is in web.go.
func OAuth(route *routing.Router, cfg *config.Config) {
	route.Get("/.well-known/oauth-authorization-server", oauth.Server).Name("oauth.server")
	// Apps look here for a server at /v1/mcp, and older ones without the path.
	route.Get("/.well-known/oauth-protected-resource/v1/mcp", oauth.Resource).Name("oauth.resource")
	route.Get("/.well-known/oauth-protected-resource", oauth.Resource)
	route.Post("/oauth/token", oauth.Token).Name("oauth.token")
	route.Post("/oauth/revoke", oauth.Revoke).Name("oauth.revoke")
}

func health(*web.Request) *web.Response {
	return web.JSON(map[string]string{"status": "ok"})
}
