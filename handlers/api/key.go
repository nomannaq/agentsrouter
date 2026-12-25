// Package api authenticates agents on /v1.
package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/internal/accounts"
	"app/internal/oauth"
	"app/services"
)

// failedKeyAttemptsPerMinute is how many invalid keys one network may send
// before later requests are refused without a lookup.
const failedKeyAttemptsPerMinute = 10

const failedKeyAttemptsKey = "api-key-failures:"

// RequestsPerMinute is how many requests one API key may send. It can send them
// all at once, and then gets one back every half second.
const RequestsPerMinute = 120

const requestsKey = "api-key-requests:"

type credentialKey struct{}

type credential struct {
	orgID int64
	keyID int64
}

// Key requires Authorization: Bearer and puts the org and key IDs on the request.
// Failed keys are counted per network before the lookup, and requests per valid key after it.
type Key struct {
	// Apps also lets in connected apps with an access token, and tells apps
	// without one where people sign in. Those tokens are for MCP only.
	//
	// Failures aren't counted then. Everyone who uses Claude or ChatGPT reaches
	// us from the same few addresses, so one person could lock out all the others.
	// Keys and tokens are far too long to guess.
	Apps bool
}

func (k Key) Handle(r *web.Request, next web.Next) *web.Response {
	limit := rate.PerMinute(failedKeyAttemptsPerMinute)
	// The visitor's address once trusted proxies are set, and the socket peer's until then.
	// An IPv6 visitor counts as a whole /64, because one connection has that many addresses.
	bucket := failedKeyAttemptsKey + r.IPNetwork()

	if !k.Apps {
		if _, err := rate.Check(r, bucket, limit); err != nil {
			return rateLimited(err, "Too many failed attempts.")
		}
	}

	key, ok := bearerKey(r.Header.Get("Authorization"))
	if !ok {
		return k.unauthorized(r, "missing_api_key", "Missing API key.")
	}

	orgID, keyID, err := k.authenticate(r, key)
	if errors.Is(err, accounts.ErrInvalidToken) {
		return k.unauthorized(r, "invalid_token", "The access token is invalid, expired or revoked.")
	}
	if errors.Is(err, accounts.ErrInvalidKey) {
		if !k.Apps {
			if err := rate.Hit(r, bucket, limit); err != nil {
				return web.Fail(err)
			}
		}

		return k.unauthorized(r, "invalid_api_key", "Invalid API key. It may have been disabled or deleted, or have expired.")
	}
	if errors.Is(err, accounts.ErrAddressNotAllowed) {
		// Not counted. For the key, someone who stole it could use up its owner's
		// requests. For the network, it would lock out the other keys there.
		return ErrorResponse(http.StatusForbidden, "address_not_allowed", fmt.Sprintf(
			"This API key can't be used from your IP address, %s. An owner or admin of the workspace can change that: %s/keys", r.IP(), Issuer(r)))
	}
	if err != nil {
		return web.Fail(err)
	}

	r = withCredential(r, orgID, keyID)
	if err := CountRequest(r); err != nil {
		return rateLimited(err, TooManyRequests)
	}

	return next(r)
}

func (k Key) authenticate(r *web.Request, key string) (orgID, keyID int64, err error) {
	if k.Apps && accounts.IsAccessToken(key) {
		return services.From(r).Accounts.AuthenticateToken(r, key)
	}

	return services.From(r).Accounts.Authenticate(r, key, r.IP())
}

// TooManyRequests tells an agent why CountRequest refused it.
var TooManyRequests = fmt.Sprintf("Too many requests. An API key can send %d a minute.", RequestsPerMinute)

// CountRequest counts one more request for the current API key. It returns a
// *rate.TooManyAttemptsError when the key is over its limit. Key counts every
// HTTP request; only one that carries several requests has to count the rest.
func CountRequest(ctx context.Context) error {
	_, keyID := Current(ctx)
	_, err := rate.Attempt(ctx, requestsKey+strconv.FormatInt(keyID, 10), rate.PerMinute(RequestsPerMinute))

	return err
}

// rateLimited says when to retry, or fails the request when err isn't a limit.
func rateLimited(err error, message string) *web.Response {
	var tooMany *rate.TooManyAttemptsError
	if !errors.As(err, &tooMany) {
		return web.Fail(err)
	}

	return ErrorResponse(http.StatusTooManyRequests, "rate_limited", message).
		WithHeader("Retry-After", tooMany.Header().Get("Retry-After"))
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

func (k Key) unauthorized(r *web.Request, code, message string) *web.Response {
	challenge := "Bearer"
	if k.Apps {
		metadata, err := URL(r, "oauth.resource")
		if err != nil {
			return web.Fail(err)
		}
		challenge = fmt.Sprintf(`Bearer resource_metadata="%s", scope="%s"`, metadata, oauth.Scope)
		// RFC 6750: no error code when nothing was sent.
		if code != "missing_api_key" {
			challenge += `, error="invalid_token"`
		}
	}

	return ErrorResponse(http.StatusUnauthorized, code, message).
		WithHeader("WWW-Authenticate", challenge)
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
