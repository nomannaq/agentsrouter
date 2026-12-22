// Package oauth holds the endpoints that apps call to sign people in: where to
// find everything, and exchanging codes and refresh tokens. People never see
// them; the page they see is in handlers/authorizations.
package oauth

import (
	"errors"
	"mime"
	"net/http"
	"net/url"
	"time"

	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/internal/accounts"
	"app/internal/oauth"
	"app/services"
)

const (
	maxFormBytes = 16 << 10
	// failuresPerMinute is per network. It is high because everyone who uses
	// Claude or ChatGPT reaches us from the same few addresses. Codes and tokens
	// can't be guessed; this only keeps someone from wasting our database's time.
	failuresPerMinute = 600
	failuresKey       = "oauth-failures:"
)

// serverMetadata is RFC 8414. The MCP library has a type for it too, but that
// one always sends jwks_uri, which we don't have.
type serverMetadata struct {
	Issuer                string   `json:"issuer"`
	AuthorizationEndpoint string   `json:"authorization_endpoint"`
	TokenEndpoint         string   `json:"token_endpoint"`
	RevocationEndpoint    string   `json:"revocation_endpoint"`
	Scopes                []string `json:"scopes_supported"`
	ResponseTypes         []string `json:"response_types_supported"`
	ResponseModes         []string `json:"response_modes_supported"`
	GrantTypes            []string `json:"grant_types_supported"`
	TokenAuthMethods      []string `json:"token_endpoint_auth_methods_supported"`
	RevocationAuthMethods []string `json:"revocation_endpoint_auth_methods_supported"`
	CodeChallengeMethods  []string `json:"code_challenge_methods_supported"`
	ClientIDDocuments     bool     `json:"client_id_metadata_document_supported"`
	SendsIssuer           bool     `json:"authorization_response_iss_parameter_supported"`
}

// Server says how to sign people in here.
func Server(r *web.Request) *web.Response {
	authorize, errAuthorize := api.IssuerURL(r, "oauth.authorize")
	token, errToken := api.IssuerURL(r, "oauth.token")
	revoke, errRevoke := api.IssuerURL(r, "oauth.revoke")
	if err := errors.Join(errAuthorize, errToken, errRevoke); err != nil {
		return web.Fail(err)
	}

	return web.JSON(serverMetadata{
		Issuer:                api.Issuer(r),
		AuthorizationEndpoint: authorize,
		TokenEndpoint:         token,
		RevocationEndpoint:    revoke,
		Scopes:                []string{oauth.Scope},
		ResponseTypes:         []string{"code"},
		ResponseModes:         []string{"query"},
		GrantTypes:            []string{"authorization_code", "refresh_token"},
		TokenAuthMethods:      []string{"none"},
		RevocationAuthMethods: []string{"none"},
		CodeChallengeMethods:  []string{"S256"},
		ClientIDDocuments:     true,
		SendsIssuer:           true,
	})
}

// Resource says who signs people in for our MCP server.
func Resource(r *web.Request) *web.Response {
	resource, err := api.URL(r, "api.mcp")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(oauthex.ProtectedResourceMetadata{
		Resource:               resource,
		AuthorizationServers:   []string{api.Issuer(r)},
		ScopesSupported:        []string{oauth.Scope},
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "agentsrouter",
	})
}

// Token exchanges a code or a refresh token for new tokens.
func Token(r *web.Request) *web.Response {
	limit, bucket := rate.PerMinute(failuresPerMinute), failuresKey+r.IPNetwork()
	if _, err := rate.Check(r, bucket, limit); err != nil {
		return limited(err)
	}
	form, refusal := readForm(r)
	if refusal != nil {
		return refuse(refusal)
	}
	resource, err := api.URL(r, "api.mcp")
	if err != nil {
		return web.Fail(err)
	}
	if !oauth.IsResource(form.Get("resource"), resource) {
		return refuse(&oauth.Error{Code: oauth.CodeInvalidTarget, Description: "The token is for another server."})
	}

	tokens, err := exchange(r, form)
	if errors.Is(err, accounts.ErrInvalidGrant) {
		if err := rate.Hit(r, bucket, limit); err != nil {
			return web.Fail(err)
		}

		return refuse(&oauth.Error{Code: oauth.CodeInvalidGrant, Description: "The code or refresh token is invalid, expired, revoked or for another app."})
	}
	if refusal, ok := oauth.AsError(err); ok {
		return refuse(refusal)
	}
	if err != nil {
		return web.Fail(err)
	}

	return noStore(web.JSON(struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int64  `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
		Scope        string `json:"scope"`
	}{tokens.Access, "Bearer", int64(tokens.ExpiresIn / time.Second), tokens.Refresh, oauth.Scope}))
}

func exchange(r *web.Request, form url.Values) (accounts.Tokens, error) {
	svc := services.From(r).Accounts
	switch form.Get("grant_type") {
	case "authorization_code":
		return svc.ExchangeCode(r, accounts.CodeExchange{
			Code: form.Get("code"), ClientID: form.Get("client_id"),
			RedirectURI: form.Get("redirect_uri"), Verifier: form.Get("code_verifier"),
		})
	case "refresh_token":
		return svc.RefreshTokens(r, form.Get("refresh_token"), form.Get("client_id"))
	default:
		return accounts.Tokens{}, &oauth.Error{
			Code: oauth.CodeUnsupportedGrantType, Description: "Use authorization_code or refresh_token.",
		}
	}
}

// Revoke signs an app out (RFC 7009). It answers the same for a token we don't
// know, so it can't be used to test tokens.
func Revoke(r *web.Request) *web.Response {
	form, refusal := readForm(r)
	if refusal != nil {
		return refuse(refusal)
	}
	if err := services.From(r).Accounts.SignOutApp(r, form.Get("token"), form.Get("client_id")); err != nil {
		return web.Fail(err)
	}

	return noStore(web.NoContent().WithStatus(http.StatusOK))
}

// readForm reads the parameters from the body only: in the address they would
// end up in logs.
func readForm(r *web.Request) (url.Values, *oauth.Error) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/x-www-form-urlencoded" {
		return nil, &oauth.Error{Code: oauth.CodeInvalidRequest, Description: "Send the parameters as application/x-www-form-urlencoded."}
	}
	r.Body = http.MaxBytesReader(nil, r.Body, maxFormBytes)
	if err := r.ParseForm(); err != nil {
		return nil, &oauth.Error{Code: oauth.CodeInvalidRequest, Description: "The body isn't a valid form."}
	}
	for name, values := range r.PostForm {
		if len(values) > 1 {
			return nil, &oauth.Error{Code: oauth.CodeInvalidRequest, Description: "Parameter sent more than once: " + name}
		}
	}
	if r.PostForm.Get("client_id") == "" {
		return nil, &oauth.Error{Code: oauth.CodeInvalidRequest, Description: "client_id is missing."}
	}

	return r.PostForm, nil
}

func refuse(refusal *oauth.Error) *web.Response {
	return answer(http.StatusBadRequest, refusal.Code, refusal.Description)
}

func limited(err error) *web.Response {
	var tooMany *rate.TooManyAttemptsError
	if !errors.As(err, &tooMany) {
		return web.Fail(err)
	}

	return answer(http.StatusTooManyRequests, "temporarily_unavailable", "Too many failed attempts.").
		WithHeader("Retry-After", tooMany.Header().Get("Retry-After"))
}

func answer(status int, code, description string) *web.Response {
	return noStore(web.JSON(struct {
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}{code, description}).WithStatus(status))
}

func noStore(res *web.Response) *web.Response {
	return res.WithHeader("Cache-Control", "no-store")
}
