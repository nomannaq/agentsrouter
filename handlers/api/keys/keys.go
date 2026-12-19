// Package keys answers /v1/key for a request that api.Key has authenticated.
package keys

import (
	"go.laravel.com/web"

	"app/handlers/api"
)

// Show returns the org and key the request authenticated with.
func Show(r *web.Request) *web.Response {
	orgID, keyID := api.Current(r)

	return web.JSON(map[string]int64{
		"key_id": keyID,
		"org_id": orgID,
	})
}
