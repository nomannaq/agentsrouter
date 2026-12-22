// Package oauth checks what an app sends when it asks someone to sign in: who
// the app is, where it wants the answer, and whether we support the request.
// It reads the app's public document and never touches the database. Codes and
// tokens belong to accounts.
package oauth

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// Scope is the one permission an app can get: finding and calling tools.
const Scope = "tools"

// Error codes from RFC 6749 and RFC 8707, which apps act on.
const (
	CodeAccessDenied            = "access_denied"
	CodeInvalidClient           = "invalid_client"
	CodeInvalidGrant            = "invalid_grant"
	CodeInvalidRequest          = "invalid_request"
	CodeInvalidTarget           = "invalid_target"
	CodeUnsupportedGrantType    = "unsupported_grant_type"
	CodeUnsupportedResponseType = "unsupported_response_type"
)

// Error is a request we refuse. Description is safe to show to people and apps.
type Error struct {
	Code        string
	Description string
}

func (e *Error) Error() string { return "oauth: " + e.Code + ": " + e.Description }

// Service finds apps and checks their requests.
type Service struct {
	http *http.Client
}

// New returns a service that reads app documents from public addresses only.
func New() *Service {
	return &Service{http: newHTTPClient(dialPublic)}
}

// Authorization is an app's checked request to sign someone in.
type Authorization struct {
	Client Client
	// RedirectURI is where the answer goes. It is set only once it is known to
	// belong to Client.
	RedirectURI   string
	CodeChallenge string
	state         string
}

// Authorize checks an app's sign-in request for resource, our MCP server. A
// refusal is an *Error. If the returned RedirectURI is set even so, the app can
// be told, with Refused. Without one, nobody may be sent anywhere.
func (s *Service) Authorize(ctx context.Context, query url.Values, resource string) (Authorization, error) {
	if name, ok := repeated(query); ok {
		return Authorization{}, &Error{CodeInvalidRequest, "The app sent " + name + " more than once."}
	}
	client, err := s.client(ctx, query.Get("client_id"))
	if err != nil {
		return Authorization{}, err
	}
	redirectURI := query.Get("redirect_uri")
	if !client.Allows(redirectURI) {
		return Authorization{}, &Error{CodeInvalidRequest, "The address the app wants you to return to isn't one of its own."}
	}

	request := Authorization{
		Client: client, RedirectURI: redirectURI,
		CodeChallenge: query.Get("code_challenge"), state: query.Get("state"),
	}

	return request, checkRequest(query, resource)
}

func checkRequest(query url.Values, resource string) error {
	if query.Get("response_type") != "code" {
		return &Error{CodeUnsupportedResponseType, "Only the authorization code flow is supported."}
	}
	if mode := query.Get("response_mode"); mode != "" && mode != "query" {
		return &Error{CodeInvalidRequest, "Only the query response mode is supported."}
	}
	if query.Get("code_challenge_method") != "S256" || !validChallenge(query.Get("code_challenge")) {
		return &Error{CodeInvalidRequest, "A PKCE code challenge with the S256 method is required."}
	}
	if !IsResource(query.Get("resource"), resource) {
		return &Error{CodeInvalidTarget, "The app asked for access to another server."}
	}

	return nil
}

// Allowed is the address that gives the app its code.
func (a Authorization) Allowed(issuer, code string) string {
	return a.answer(issuer, url.Values{"code": {code}})
}

// Refused is the address that tells the app why it got no code.
func (a Authorization) Refused(issuer string, reason *Error) string {
	return a.answer(issuer, url.Values{"error": {reason.Code}, "error_description": {reason.Description}})
}

// answer adds iss to every answer: it tells the app which server answered, so
// a malicious one can't pass our codes off as its own (RFC 9207).
func (a Authorization) answer(issuer string, values url.Values) string {
	values.Set("iss", issuer)
	if a.state != "" {
		values.Set("state", a.state)
	}
	separator := "?"
	if strings.Contains(a.RedirectURI, "?") {
		separator = "&"
	}

	return a.RedirectURI + separator + values.Encode()
}

// IsResource reports whether asked names our server. Older apps don't send it,
// and there is only one it could be.
func IsResource(asked, ours string) bool {
	if asked == "" {
		return true
	}
	a, err := url.Parse(asked)
	if err != nil || a.User != nil || a.RawQuery != "" || a.Fragment != "" {
		return false
	}
	b, err := url.Parse(ours)
	if err != nil {
		return false
	}

	return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host) &&
		strings.TrimSuffix(a.EscapedPath(), "/") == strings.TrimSuffix(b.EscapedPath(), "/")
}

// repeated names a parameter that was sent twice, which OAuth forbids: two
// readers could each pick another one.
func repeated(values url.Values) (string, bool) {
	for _, name := range []string{
		"client_id", "redirect_uri", "response_type", "response_mode",
		"code_challenge", "code_challenge_method", "state", "resource",
	} {
		if len(values[name]) > 1 {
			return name, true
		}
	}

	return "", false
}

// validChallenge reports whether s is a base64url SHA-256.
func validChallenge(s string) bool {
	sum, err := base64.RawURLEncoding.Strict().DecodeString(s)

	return err == nil && len(sum) == 32
}

// AsError returns the refusal in err, if it is one.
func AsError(err error) (*Error, bool) {
	return errors.AsType[*Error](err)
}
