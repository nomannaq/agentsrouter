package feature_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/auth"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/models"
	"app/services"
	"app/tests"
)

const (
	testApp         = "https://claude.example.com/client.json"
	testAppReturn   = "https://claude.example.com/callback"
	testAppVerifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	testAppURL      = "https://app.example.test"
	testAPIURL      = "https://api.example.test"
	testMCPURL      = testAPIURL + "/v1/mcp"
)

type tokenAnswer struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

// newOAuthClient has the dashboard and the API on their own hosts, as in
// production, and an app whose details are at testApp.
func newOAuthClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_URL": testAppURL, "API_URL": testAPIURL}))
	app := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"client_id":%q,"client_name":"Claude","redirect_uris":[%q,"http://localhost/callback"]}`, testApp, testAppReturn)
	}))
	t.Cleanup(app.Close)
	services.From(client.Context()).OAuth.UseServer(app.Listener.Addr().String(), app.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs)
	return client
}

// signInRequest is the page an app opens, with some parameters changed. An empty value drops one.
func signInRequest(changes ...string) string {
	sum := sha256.Sum256([]byte(testAppVerifier))
	query := url.Values{
		"client_id": {testApp}, "redirect_uri": {testAppReturn}, "response_type": {"code"}, "scope": {"tools"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
		"state": {"state-1"}, "resource": {testMCPURL},
	}
	for pair := range slices.Chunk(changes, 2) {
		query.Set(pair[0], pair[1])
		if pair[1] == "" {
			query.Del(pair[0])
		}
	}
	return "/oauth/authorize?" + query.Encode()
}

func inWorkspace(orgID int64) url.Values {
	return url.Values{"workspace": {fmt.Sprint(orgID)}}
}

// allowApp clicks Allow and returns what the app is told.
func allowApp(t *testing.T, client *laraveltest.Client, user *models.User, orgID int64) url.Values {
	t.Helper()
	res := client.NewBrowser().ActingAs(user).Post(signInRequest(), inWorkspace(orgID)).AssertFound()
	answer, err := url.Parse(res.Header.Get("Location"))
	if err != nil || !strings.HasPrefix(answer.String(), testAppReturn+"?") {
		t.Fatalf("returned to %q, %v", answer, err)
	}
	return answer.Query()
}

func postForm(client *laraveltest.Client, path string, changes url.Values, names ...string) *webtest.Response {
	form := url.Values{"client_id": {testApp}}
	for name, values := range changes {
		form[name] = values
	}
	for _, name := range names {
		form.Del(name)
	}
	return client.NewBrowser().PostBody(path, "application/x-www-form-urlencoded", []byte(form.Encode()))
}

func codeForm(code string) url.Values {
	return url.Values{
		"grant_type": {"authorization_code"}, "code": {code}, "code_verifier": {testAppVerifier},
		"redirect_uri": {testAppReturn}, "resource": {testMCPURL},
	}
}

func connectApp(t *testing.T, client *laraveltest.Client, user *models.User, orgID int64) tokenAnswer {
	t.Helper()
	code := allowApp(t, client, user, orgID).Get("code")
	return postForm(client, "/oauth/token", codeForm(code)).AssertOK().JSON[tokenAnswer]()
}

func callMCP(t *testing.T, client *laraveltest.Client, token string) *webtest.Response {
	t.Helper()
	version := mcpVersions[2]
	return client.NewBrowser().Do(mcpRequest(t.Context(), token, version, "tools/list", "", mcpMessage(t, version, 1, "tools/list", nil)))
}

// appTransport sends an app's requests to the test app, wherever they are addressed.
type appTransport struct {
	mu     sync.Mutex
	client *laraveltest.Client
}

func (a *appTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	body := req.Body
	if body == nil {
		body = http.NoBody
	}
	sent := httptest.NewRequestWithContext(req.Context(), req.Method, req.URL.String(), body)
	sent.Header = req.Header.Clone()
	res := a.client.NewBrowser().WithoutRedirects().Do(sent)
	return &http.Response{
		StatusCode: res.Status, Status: http.StatusText(res.Status), Header: res.Header,
		Body: io.NopCloser(strings.NewReader(res.Body)), Request: req, ProtoMajor: 1, ProtoMinor: 1,
	}, nil
}

// The official client starts with nothing but the MCP address, as a person types it.
func TestTheOfficialClientSignsInAndCallsATool(t *testing.T) {
	client := newOAuthClient(t)
	user, orgID := tests.VerifiedUser(t, client)
	web := &http.Client{Transport: &appTransport{client: client}}
	signIns := 0
	handler, err := auth.NewAuthorizationCodeHandler(&auth.AuthorizationCodeHandlerConfig{
		ClientIDMetadataDocumentConfig: &auth.ClientIDMetadataDocumentConfig{URL: testApp},
		RedirectURL:                    testAppReturn,
		Client:                         web,
		AuthorizationCodeFetcher: func(_ context.Context, args *auth.AuthorizationArgs) (*auth.AuthorizationResult, error) {
			signIns++
			path, ok := strings.CutPrefix(args.URL, testAppURL)
			if !ok {
				t.Errorf("sign-in is at %s, want it on the dashboard's host", args.URL)
			}
			person := client.NewBrowser().ActingAs(&user)
			person.Get(path).AssertOK().AssertInertia("Authorize").AssertProp("app.name", "Claude")
			res := person.Post(path, inWorkspace(orgID)).AssertFound()
			answer, err := url.Parse(res.Header.Get("Location"))
			if err != nil {
				return nil, err
			}
			query := answer.Query()
			return &auth.AuthorizationResult{Code: query.Get("code"), State: query.Get("state"), Iss: query.Get("iss")}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	session, err := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test", Version: "1"}, nil).
		Connect(t.Context(), &mcpsdk.StreamableClientTransport{Endpoint: testMCPURL, HTTPClient: web, OAuthHandler: handler}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	result, err := session.CallTool(t.Context(), &mcpsdk.CallToolParams{Name: "search_tools", Arguments: map[string]any{"query": "web search"}})
	if err != nil || result.IsError {
		t.Fatalf("search = %+v, %v", result, err)
	}
	if text := result.Content[0].(*mcpsdk.TextContent).Text; !strings.Contains(text, "exa/search") {
		t.Errorf("search = %s", text)
	}
	if signIns != 1 {
		t.Errorf("signed in %d times, want once", signIns)
	}
}

func TestWhereAppsFindTheSignIn(t *testing.T) {
	client := newOAuthClient(t)
	resource := map[string]any{
		"resource": testMCPURL, "authorization_servers": []string{testAppURL}, "scopes_supported": []string{"tools"},
		"bearer_methods_supported": []string{"header"}, "resource_name": "agentsrouter",
	}
	client.Get("/.well-known/oauth-protected-resource/v1/mcp").AssertOK().AssertJSON(resource)
	client.Get("/.well-known/oauth-protected-resource").AssertOK().AssertJSON(resource)
	client.Get("/.well-known/oauth-authorization-server").AssertOK().AssertExactJSON(map[string]any{
		"issuer":                                         testAppURL,
		"authorization_endpoint":                         testAppURL + "/oauth/authorize",
		"token_endpoint":                                 testAppURL + "/oauth/token",
		"revocation_endpoint":                            testAppURL + "/oauth/revoke",
		"scopes_supported":                               []string{"tools"},
		"response_types_supported":                       []string{"code"},
		"response_modes_supported":                       []string{"query"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"token_endpoint_auth_methods_supported":          []string{"none"},
		"revocation_endpoint_auth_methods_supported":     []string{"none"},
		"code_challenge_methods_supported":               []string{"S256"},
		"client_id_metadata_document_supported":          true,
		"authorization_response_iss_parameter_supported": true,
	})

	want := `Bearer resource_metadata="` + testAPIURL + `/.well-known/oauth-protected-resource/v1/mcp", scope="tools"`
	client.PostJSON("/v1/mcp", nil).AssertUnauthorized().AssertHeader("WWW-Authenticate", want)
	callMCP(t, client, "ar_at_unknown").AssertUnauthorized().AssertHeader("WWW-Authenticate", want+`, error="invalid_token"`)
}

// With one address for everything, as in development, it is all there.
func TestTheSignInWithoutAnAPIURL(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_URL": "http://localhost:8000/"}))
	client.Get("/.well-known/oauth-protected-resource/v1/mcp").AssertOK().
		AssertJSONPath("resource", "http://localhost:8000/v1/mcp").
		AssertJSONPath("authorization_servers.0", "http://localhost:8000")
	client.Get("/.well-known/oauth-authorization-server").AssertOK().
		AssertJSONPath("issuer", "http://localhost:8000").
		AssertJSONPath("token_endpoint", "http://localhost:8000/oauth/token")
}

func TestTheConsentPage(t *testing.T) {
	client := newOAuthClient(t)
	user, orgID := tests.VerifiedUser(t, client)
	_, otherOrg := tests.VerifiedUser(t, client)
	joinOrg(t, client.Context(), otherOrg, user.ID, accounts.RoleMember)
	_, foreignOrg := tests.VerifiedUser(t, client)
	as := client.ActingAs(&user)

	page := as.Get(signInRequest()).AssertOK().AssertInertia("Authorize").
		AssertHeader("X-Frame-Options", "DENY").
		AssertHeader("Content-Security-Policy", "frame-ancestors 'none'").
		AssertHeader("Cache-Control", "no-store").
		AssertProp("app.name", "Claude").
		AssertProp("app.host", "claude.example.com").
		AssertProp("app.return_host", "claude.example.com").
		AssertProp("app.local", false).
		AssertPropCount("workspaces", 2).
		AssertProp("suggested", orgID)
	denied, err := url.Parse(page.Prop[string]("deny_url"))
	if err != nil {
		t.Fatal(err)
	}
	if query := denied.Query(); denied.Host != "claude.example.com" || query.Get("error") != "access_denied" || query.Get("state") != "state-1" || query.Get("iss") != testAppURL {
		t.Errorf("deny goes to %s", denied)
	}

	as.Get(signInRequest("redirect_uri", "http://localhost:3118/callback")).AssertOK().
		AssertProp("app.local", true).AssertProp("app.return_host", "localhost:3118")

	// The role in the chosen workspace counts, not the one the dashboard shows.
	as.Post(signInRequest(), inWorkspace(otherOrg)).AssertForbidden()
	as.From(signInRequest()).Post(signInRequest(), inWorkspace(foreignOrg)).AssertInvalid("workspace")
	as.From(signInRequest()).Post(signInRequest(), nil).AssertInvalid("workspace")
	for _, org := range []int64{otherOrg, foreignOrg} {
		if keys, err := tests.Accounts(t).Keys(client.Context(), org); err != nil || len(keys) != 0 {
			t.Errorf("workspace %d has %d keys, %v", org, len(keys), err)
		}
	}

	// Someone who is only a member can go no further.
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), otherOrg, member.ID, accounts.RoleMember)
	client.ActingAs(&member).Get(signInRequest()).AssertOK().
		AssertProp("suggested", 0).AssertProp("workspaces.0.can_connect", false)
	client.ActingAs(&member).Post(signInRequest(), inWorkspace(otherOrg)).AssertForbidden()

	// An admin can.
	admin := client.Create(factories.User)
	joinOrg(t, client.Context(), otherOrg, admin.ID, accounts.RoleAdmin)
	if answer := allowApp(t, client, &admin, otherOrg); answer.Get("code") == "" || answer.Get("state") != "state-1" || answer.Get("iss") != testAppURL {
		t.Errorf("the app was told %v", answer)
	}
}

func TestUnsafeSignInRequestsGoNowhere(t *testing.T) {
	client := newOAuthClient(t)
	user, orgID := tests.VerifiedUser(t, client)
	as := client.ActingAs(&user)

	for name, path := range map[string]string{
		"no app":          signInRequest("client_id", ""),
		"unknown app":     signInRequest("client_id", "https://claude.example.com/other.json"),
		"another address": signInRequest("redirect_uri", "https://evil.example.com/callback"),
		"nothing at all":  "/oauth/authorize",
	} {
		for _, res := range []*webtest.Response{as.Get(path), as.Post(path, inWorkspace(orgID))} {
			res.AssertOK().AssertInertia("Authorize").AssertProp("problem.return_url", "").AssertPropMissing("deny_url")
			if t.Failed() {
				t.Fatal(name)
			}
		}
	}

	// The app is known here, so it can be told, once the person clicks.
	for code, path := range map[string]string{
		"invalid_request":           signInRequest("code_challenge", ""),
		"unsupported_response_type": signInRequest("response_type", "token"),
		"invalid_target":            signInRequest("resource", "https://evil.example.com/mcp"),
	} {
		res := as.Post(path, inWorkspace(orgID)).AssertOK().AssertInertia("Authorize")
		back, err := url.Parse(res.Prop[string]("problem.return_url"))
		if err != nil {
			t.Fatal(err)
		}
		if query := back.Query(); back.Host != "claude.example.com" || query.Get("error") != code || query.Get("iss") != testAppURL || query.Get("state") != "state-1" {
			t.Errorf("%s returns to %s", code, back)
		}
	}
	if keys, err := tests.Accounts(t).Keys(client.Context(), orgID); err != nil || len(keys) != 0 {
		t.Errorf("%d apps were connected, %v", len(keys), err)
	}
}

func TestLoggingInReturnsToTheConsentPage(t *testing.T) {
	client := newOAuthClient(t)
	user, _ := tests.VerifiedUser(t, client)
	client.Get(signInRequest()).AssertRedirect("/login")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertOK().AssertInertia("Authorize").AssertProp("app.name", "Claude")
}

func TestANewPersonReturnsToTheConsentPage(t *testing.T) {
	client := newOAuthClient(t)
	client.Get(signInRequest()).AssertRedirect("/login")
	client.Post("/register", url.Values{
		"name": {"New"}, "email": {"new@example.com"}, "password": {"a-Long-passw0rd"}, "password_confirmation": {"a-Long-passw0rd"},
	}).AssertRedirect("/email/verify")
	if _, err := db.Exec(client.Context(), "update users set email_verified_at = now() where email = ?", "new@example.com"); err != nil {
		t.Fatal(err)
	}
	client.Get("/email/verify").AssertOK().AssertInertia("Onboarding")
	client.Post("/onboarding", url.Values{"name": {"New workspace"}}).
		AssertOK().AssertInertia("Authorize").AssertProp("workspaces.0.name", "New workspace")

	// Without an app waiting, a new workspace gets the usual steps.
	other := client.Create(factories.User)
	client.NewBrowser().ActingAs(&other).Post("/onboarding", url.Values{"name": {"Other"}}).AssertRedirect("/onboarding/invite")
}

func TestTokens(t *testing.T) {
	client := newOAuthClient(t)
	user, orgID := tests.VerifiedUser(t, client)
	code := allowApp(t, client, &user, orgID).Get("code")

	res := postForm(client, "/oauth/token", codeForm(code)).AssertOK().AssertHeader("Cache-Control", "no-store")
	first := res.JSON[tokenAnswer]()
	if first.TokenType != "Bearer" || first.ExpiresIn != 3600 || first.Scope != "tools" || first.AccessToken == "" || first.RefreshToken == "" {
		t.Errorf("tokens = %+v", first)
	}
	callMCP(t, client, first.AccessToken).AssertOK().AssertSee("search_tools")
	// The refresh token isn't an access token.
	callMCP(t, client, first.RefreshToken).AssertUnauthorized()

	refresh := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {first.RefreshToken}}
	second := postForm(client, "/oauth/token", refresh).AssertOK().JSON[tokenAnswer]()
	callMCP(t, client, second.AccessToken).AssertOK()

	postForm(client, "/oauth/revoke", url.Values{"token": {second.RefreshToken}}).AssertOK().AssertHeader("Cache-Control", "no-store")
	callMCP(t, client, second.AccessToken).AssertUnauthorized().AssertJSON(map[string]any{"error": map[string]any{"code": "invalid_token"}})
	postForm(client, "/oauth/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {second.RefreshToken}}).
		AssertBadRequest().AssertJSONPath("error", "invalid_grant")
	postForm(client, "/oauth/revoke", url.Values{"token": {"unknown"}}).AssertOK()
}

func TestTokenRefusals(t *testing.T) {
	client := newOAuthClient(t)
	user, orgID := tests.VerifiedUser(t, client)
	code := allowApp(t, client, &user, orgID).Get("code")
	with := func(name, value string) url.Values {
		form := codeForm(code)
		form.Set(name, value)
		return form
	}

	for name, tc := range map[string]struct {
		form url.Values
		code string
	}{
		"another verifier": {with("code_verifier", strings.Repeat("a", 43)), "invalid_grant"},
		"another app":      {with("client_id", "https://evil.example.com/client.json"), "invalid_grant"},
		"another address":  {with("redirect_uri", "https://claude.example.com/other"), "invalid_grant"},
		"another server":   {with("resource", "https://evil.example.com/mcp"), "invalid_target"},
		"unknown code":     {with("code", "ar_code_unknown"), "invalid_grant"},
		"unknown grant":    {with("grant_type", "password"), "unsupported_grant_type"},
	} {
		res := postForm(client, "/oauth/token", tc.form).AssertBadRequest().AssertHeader("Cache-Control", "no-store")
		if got := res.JSON[map[string]string]()["error"]; got != tc.code {
			t.Errorf("%s: %s, want %s", name, got, tc.code)
		}
	}

	twice := codeForm(code)
	twice.Add("code", code)
	postForm(client, "/oauth/token", twice).AssertBadRequest().AssertJSONPath("error", "invalid_request")
	postForm(client, "/oauth/token", codeForm(code), "client_id").AssertBadRequest().AssertJSONPath("error", "invalid_request")
	// An address ends up in logs.
	postForm(client, "/oauth/token?"+codeForm(code).Encode(), nil).AssertBadRequest().AssertJSONPath("error", "unsupported_grant_type")
	client.PostJSON("/oauth/token", map[string]string{"code": code}).AssertBadRequest().AssertJSONPath("error", "invalid_request")
	client.Get("/oauth/token").AssertStatus(http.StatusMethodNotAllowed)

	// None of these used up the code. Using it twice ends the sign-in.
	tokens := postForm(client, "/oauth/token", codeForm(code)).AssertOK().JSON[tokenAnswer]()
	callMCP(t, client, tokens.AccessToken).AssertOK()
	postForm(client, "/oauth/token", codeForm(code)).AssertBadRequest().AssertJSONPath("error", "invalid_grant")
	callMCP(t, client, tokens.AccessToken).AssertUnauthorized()
}

func TestAnAccessTokenWorksOnlyForMCP(t *testing.T) {
	client := newOAuthClient(t)
	user, orgID := tests.VerifiedUser(t, client)
	tokens := connectApp(t, client, &user, orgID)

	for _, path := range []string{"/v1/key", "/v1/tools"} {
		client.NewBrowser().WithToken(tokens.AccessToken).GetJSON(path).AssertUnauthorized().
			AssertHeader("WWW-Authenticate", "Bearer").
			AssertJSON(map[string]any{"error": map[string]any{"code": "invalid_api_key"}})
	}
	client.NewBrowser().WithToken(tokens.AccessToken).Get("/home").AssertRedirect("/login")

	key, _, err := tests.Accounts(t).CreateKey(client.Context(), orgID, user.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	callMCP(t, client, key).AssertOK()
}

// Everyone who uses Claude comes from the same addresses, and anyone can make
// its servers send us bad codes.
func TestOnePersonsBadTokensDontLockOutTheOthers(t *testing.T) {
	client := newOAuthClient(t)
	client.Freeze()
	user, orgID := tests.VerifiedUser(t, client)
	tokens := connectApp(t, client, &user, orgID)

	for range 700 {
		callMCP(t, client, "ar_at_unknown").AssertUnauthorized()
		callMCP(t, client, "ar_live_unknown").AssertUnauthorized()
		postForm(client, "/oauth/token", codeForm("ar_code_unknown")).AssertBadRequest()
	}
	callMCP(t, client, tokens.AccessToken).AssertOK()
	postForm(client, "/oauth/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {tokens.RefreshToken}}).AssertOK()
	// The rest of the API has its own count.
	client.WithToken("not-a-key").GetJSON("/v1/key").AssertUnauthorized()
}

func TestConnectedAgents(t *testing.T) {
	client := newOAuthClient(t)
	owner, orgID := tests.VerifiedUser(t, client)
	tokens := connectApp(t, client, &owner, orgID)
	if _, _, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "ci", nil); err != nil {
		t.Fatal(err)
	}
	callMCP(t, client, tokens.AccessToken).AssertOK()

	as := client.ActingAs(&owner)
	as.Get("/keys").AssertOK().AssertPropCount("keys", 1).AssertProp("keys.0.name", "ci")
	page := as.Get("/keys/agents").AssertOK().
		AssertProp("can_manage", true).AssertProp("mcp_url", testAPIURL+"/v1/mcp").
		AssertPropCount("agents", 1).AssertProp("agents.0.name", "Claude").AssertProp("agents.0.host", "claude.example.com").AssertProp("agents.0.owner_name", owner.Name)
	path := fmt.Sprintf("/keys/agents/%d", page.Prop[int64]("agents.0.id"))
	if page.Prop[*string]("agents.0.last_used_at") == nil {
		t.Error("the agent was used, but the page says never")
	}
	as.Get("/billing").AssertOK().AssertSee("Claude (" + owner.Name + ")")

	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	client.NewBrowser().ActingAs(&member).Get("/keys/agents").AssertOK().
		AssertProp("can_manage", false).AssertPropCount("agents", 1)
	client.NewBrowser().ActingAs(&member).Delete(path).AssertForbidden()
	stranger, _ := tests.VerifiedUser(t, client)
	client.NewBrowser().ActingAs(&stranger).Get("/keys/agents").AssertOK().AssertPropCount("agents", 0)
	client.NewBrowser().ActingAs(&stranger).Delete(path).AssertNotFound()
	callMCP(t, client, tokens.AccessToken).AssertOK()

	// A refused agent says where a person can change that.
	link := fmt.Sprintf("%s/keys/agents?workspace=%d", testAppURL, orgID)
	if err := tests.Accounts(t).LimitKey(client.Context(), orgID, owner.ID, page.Prop[int64]("agents.0.id"), []catalog.Category{catalog.CategoryPeople}); err != nil {
		t.Fatal(err)
	}
	toolFixture{client: client, token: tokens.AccessToken}.assertMCPError(t, map[string]any{"tool": "exa/search"}, "describe_tool",
		"tool_not_allowed: This agent may not use this kind of tool. An owner or admin of the workspace can change that: "+link)
	if err := tests.Accounts(t).LimitKey(client.Context(), orgID, owner.ID, page.Prop[int64]("agents.0.id"), nil); err != nil {
		t.Fatal(err)
	}
	as.Get("/keys/agents")
	as.PatchJSON(fmt.Sprintf("/keys/%d/sites", page.Prop[int64]("agents.0.id")), map[string]any{"reach": "listed", "sites": "example.com"}).AssertRedirect("/keys/agents")
	as.Get("/keys/agents").AssertProp("agents.0.sites.0", "example.com")
	toolFixture{client: client, token: tokens.AccessToken}.assertMCPError(t, map[string]any{"tool": "emailable/verify", "arguments": map[string]string{"email": "ann@evil.com"}}, "call_tool",
		"site_not_allowed: This agent may use this tool only with certain sites, and evil.com isn't one of them. "+
			"The tool's details list them, and an owner or admin of the workspace can change them: "+link)

	as.Get("/onboarding/key").AssertOK().AssertPropCount("agents", 1)
	as.Delete(path).AssertRedirect("/keys/agents").AssertFlash("status", "Agent disconnected.").AssertPropCount("agents", 0)
	as.Get("/keys").AssertOK().AssertPropCount("keys", 1)
	callMCP(t, client, tokens.AccessToken).AssertUnauthorized()
	postForm(client, "/oauth/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {tokens.RefreshToken}}).
		AssertBadRequest().AssertJSONPath("error", "invalid_grant")
}

// Laravel checks hosts everywhere but in development and tests.
func TestBothHostsAreTrustedAndNoOthers(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "staging", "APP_URL": testAppURL, "API_URL": testAPIURL}))
	for host, status := range map[string]int{
		"app.example.test": http.StatusOK, "api.example.test": http.StatusOK,
		"example.test": http.StatusBadRequest, "evil.example.com": http.StatusBadRequest,
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://"+host+"/v1/health", nil)
		if got := client.Do(req).Status; got != status {
			t.Errorf("%s = %d, want %d", host, got, status)
		}
	}
}
