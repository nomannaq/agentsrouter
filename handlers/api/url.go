package api

import (
	"cmp"
	"fmt"
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/services"
)

// Issuer names us as the server that signs people in. It is the dashboard's
// address, where they are logged in. Apps compare it letter by letter.
func Issuer(r *web.Request) string {
	return strings.TrimRight(config.From(r).App.URL, "/")
}

// IssuerURL is the address of a route on the dashboard's host, for apps that sign people in.
func IssuerURL(r *web.Request, route string) (string, error) {
	return routeAt(r, Issuer(r), route)
}

// URL is the public address of an API route, for examples on dashboard pages.
// It is built from API_URL, because the page's own host is the dashboard's.
func URL(r *web.Request, route string, params ...any) (string, error) {
	return routeAt(r, cmp.Or(services.From(r).APIURL, Issuer(r)), route, params...)
}

func routeAt(r *web.Request, base, route string, params ...any) (string, error) {
	link, err := urls.Route(r, route, params...)
	if err != nil {
		return "", err
	}
	parsed, err := url.Parse(link)
	if err != nil {
		return "", fmt.Errorf("api: url of %s: %w", route, err)
	}

	return base + parsed.EscapedPath(), nil
}
