// Package injectors puts a provider credential on an outbound request, in the
// shape the catalog's auth names. It sees credentials, never content.
package injectors

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"app/internal/catalog"
)

// Apply puts the credential on req, which the caller built from the provider's
// base_url and a catalog path. It refuses a request for any other origin, so a
// key is never sent elsewhere. The caller must not follow redirects: Go copies
// custom headers such as X-Api-Key to another host.
func Apply(req *http.Request, p catalog.Provider, secret []byte) error {
	if !providerOrigin(req, p.BaseURL) {
		return fmt.Errorf("injectors: apply %s: %w", p.ID, ErrWrongOrigin)
	}
	if !validSecret(secret) {
		return fmt.Errorf("injectors: apply %s: %w", p.ID, ErrBadSecret)
	}
	if req.Header == nil {
		req.Header = http.Header{}
	}
	key := string(secret)
	switch p.Auth.Type {
	case catalog.AuthBearer, catalog.AuthAccount:
		req.Header.Set("Authorization", "Bearer "+key)
	case catalog.AuthHeader:
		req.Header.Set(p.Auth.Name, key)
	case catalog.AuthBasic:
		username, password, ok := p.Auth.BasicCredentials(key)
		if !ok {
			return fmt.Errorf("injectors: apply %s: %w", p.ID, ErrBadSecret)
		}
		req.SetBasicAuth(username, password)
	case catalog.AuthQuery:
		// ParseQuery, not URL.Query: that one silently drops pairs it can't parse.
		q, err := url.ParseQuery(req.URL.RawQuery)
		if err != nil {
			return fmt.Errorf("injectors: apply %s: %w", p.ID, ErrBadQuery)
		}
		if q.Has(p.Auth.Name) {
			return fmt.Errorf("injectors: apply %s: %w", p.ID, ErrParamTaken)
		}
		q.Set(p.Auth.Name, key)
		req.URL.RawQuery = q.Encode()
	default:
		return fmt.Errorf("injectors: apply %s: %w", p.ID, ErrUnknownAuth)
	}
	return nil
}

// Redact cuts the query, user info and fragment from the URL in the error
// Client.Do returns, so a key sent in the query never reaches a log or a
// caller. Call it on that error directly: an error wrapping it keeps the URL
// in its own text. Other errors are returned unchanged.
func Redact(err error) error {
	ue, ok := err.(*url.Error) //nolint:errorlint // only the top-level error's text is rewritten
	if !ok {
		return err
	}
	cut := "redacted-url"
	if u, perr := url.Parse(ue.URL); perr == nil {
		cut = (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path}).String()
	}
	return &url.Error{Op: ue.Op, URL: cut, Err: ue.Err}
}

func providerOrigin(req *http.Request, baseURL string) bool {
	base, err := url.Parse(baseURL)
	if err != nil || req.URL == nil {
		return false
	}
	host := req.URL.Host
	// req.Host, when set, replaces the Host header the provider sees.
	return req.URL.Scheme == "https" && base.Scheme == "https" && host != "" &&
		strings.EqualFold(host, base.Host) && req.URL.User == nil &&
		(req.Host == "" || strings.EqualFold(req.Host, host))
}

// validSecret matches what accounts accepts for stored keys; platform keys
// come from config and skip that check.
func validSecret(s []byte) bool {
	if len(s) == 0 || len(s) > 4096 || !utf8.Valid(s) {
		return false
	}
	for _, b := range s {
		if b <= ' ' || b == 0x7f {
			return false
		}
	}
	return true
}
