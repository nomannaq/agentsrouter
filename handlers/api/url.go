package api

import (
	"cmp"
	"fmt"
	"net/url"

	"go.laravel.com/config"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/services"
)

// URL is the public address of an API route, for examples on dashboard pages.
// It is built from API_URL, because the page's own host is the dashboard's.
func URL(r *web.Request, route string, params ...any) (string, error) {
	link, err := urls.Route(r, route, params...)
	if err != nil {
		return "", err
	}
	parsed, err := url.Parse(link)
	if err != nil {
		return "", fmt.Errorf("api: url of %s: %w", route, err)
	}

	return cmp.Or(services.From(r).APIURL, config.From(r).App.URL) + parsed.EscapedPath(), nil
}
