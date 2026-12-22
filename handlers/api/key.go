// Package api authenticates agents on /v1.
package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode"

	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/internal/accounts"
	"app/services"
)

// failedKeyAttemptsPerMinute is how many invalid keys one network may send
// before later requests are refused without a lookup.
const failedKeyAttemptsPerMinute = 10

const failedKeyAttemptsKey = "api-key-failures:"

type credentialKey struct{}

type credential struct {
	orgID int64
	keyID int64
}

// Key requires Authorization: Bearer and puts the org and key IDs on the request.
// Failed keys are counted per network before the lookup; a valid key is not counted.
type Key struct{}

func (Key) Handle(r *web.Request, next web.Next) *web.Response {
	limit := rate.PerMinute(failedKeyAttemptsPerMinute)
	// The visitor's address once trusted proxies are set, and the socket peer's until then.
	// An IPv6 visitor counts as a whole /64, because one connection has that many addresses.
	bucket := failedKeyAttemptsKey + r.IPNetwork()

	if _, err := rate.Check(r, bucket, limit); err != nil {
		var tooMany *rate.TooManyAttemptsError
		if !errors.As(err, &tooMany) {
			return web.Fail(err)
		}

		return ErrorResponse(http.StatusTooManyRequests, "rate_limited", "Too many failed attempts.").
			WithHeader("Retry-After", tooMany.Header().Get("Retry-After"))
	}

	key, ok := bearerKey(r.Header.Get("Authorization"))
	if !ok {
		return unauthorized("missing_api_key", "Missing API key.")
	}

	orgID, keyID, err := services.From(r).Accounts.Authenticate(r, key)
	if errors.Is(err, accounts.ErrInvalidKey) {
		if hitErr := rate.Hit(r, bucket, limit); hitErr != nil {
			return web.Fail(hitErr)
		}

		return unauthorized("invalid_api_key", "Invalid API key.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return next(withCredential(r, orgID, keyID))
}

func withCredential(r *web.Request, orgID, keyID int64) *web.Request {
	ctx := context.WithValue(r.Context(), credentialKey{}, credential{orgID: orgID, keyID: keyID})

	return r.WithContext(ctx)
}

// Current returns the org and key Key stored on the request.
func Current(ctx context.Context) (orgID, keyID int64) {
	value, _ := ctx.Value(credentialKey{}).(credential)

	return value.orgID, value.keyID
}

// bearerKey accepts "Bearer <key>" only. BearerToken trims, so a second space
// still yields a key, and it keeps anything after the first token.
func bearerKey(header string) (string, bool) {
	scheme, key, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || key == "" || strings.ContainsFunc(key, unicode.IsSpace) {
		return "", false
	}

	return key, true
}

func unauthorized(code, message string) *web.Response {
	return ErrorResponse(http.StatusUnauthorized, code, message).
		WithHeader("WWW-Authenticate", "Bearer")
}

// ErrorResponse renders an agentsrouter API error.
func ErrorResponse(status int, code, message string) *web.Response {
	type detail struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	return web.JSON(struct {
		Error detail `json:"error"`
	}{Error: detail{Code: code, Message: message}}).WithStatus(status)
}
