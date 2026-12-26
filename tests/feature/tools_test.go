package feature_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/internal/accounts"
	"app/internal/catalog"
	"app/internal/money"
	"app/internal/relay"
	"app/services"
	"app/tests"
)

const toolPath = "/v1/tools/demo/search"
const testToolSecret = "synthetic-tool-provider-key"

type toolCredentials func(context.Context, int64, string) (relay.Credential, error)

func (toolCredentials) Allow(context.Context, int64, int64, catalog.Tool, catalog.Args) error {
	return nil
}

func (toolCredentials) ReportUse(context.Context, int64, relay.Credential, catalog.KeyStatus) error {
	return nil
}

func (f toolCredentials) Credential(ctx context.Context, orgID, _ int64, provider catalog.Provider) (relay.Credential, error) {
	return f(ctx, orgID, provider.ID)
}

func toolProvider() catalog.Provider {
	return catalog.Provider{
		ID:       "demo",
		Approval: catalog.Approval{BYOK: catalog.BYOKAllowed},
		Auth:     catalog.Auth{Type: catalog.AuthHeader, Name: "X-Api-Key"},
		Tools: []catalog.Tool{{
			ID: "search", Method: catalog.MethodPOST, Path: "/search", Timeout: 3 * time.Second,
			Params:  []catalog.Param{{Name: "q", Type: catalog.ParamString}, {Name: "empty", Type: catalog.ParamString}},
			Pricing: catalog.Pricing{Currency: money.USD, Price: []catalog.PriceLine{{Name: "call", AmountMicro: 1}}},
		}},
	}
}

type toolFixture struct {
	client                         *laraveltest.Client
	token                          string
	orgID, apiKeyID, providerKeyID int64
}

func newToolFixture(t *testing.T, options ...laraveltest.Option) toolFixture {
	t.Helper()
	client := tests.New(t, options...)
	user, orgID := tests.VerifiedUser(t, client)
	svc := services.From(client.Context())
	token, keyID, err := svc.Accounts.CreateKey(client.Context(), orgID, user.ID, "tool caller", nil)
	if err != nil {
		t.Fatal(err)
	}
	// The stored provider key satisfies the calls.provider_key_id foreign key.
	provider, ok := svc.Catalog.Provider("exa")
	if !ok || !provider.OwnKeyAllowed() {
		t.Fatal("tool fixture requires Exa to be approved for BYOK")
	}
	providerKeyID, err := svc.Accounts.PutProviderKey(client.Context(), orgID, accounts.Actor{UserID: user.ID, Role: accounts.RoleOwner}, "exa", []byte(testToolSecret))
	if err != nil {
		t.Fatal(err)
	}
	return toolFixture{client, token, orgID, keyID, providerKeyID}
}

func (f toolFixture) credential(context.Context, int64, string) (relay.Credential, error) {
	return relay.Credential{ID: f.providerKeyID, Revision: 1, Secret: []byte(testToolSecret)}, nil
}

func (f toolFixture) useProvider(p catalog.Provider, upstream *httptest.Server, credentials relay.Credentials) {
	p.BaseURL = upstream.URL
	all := services.From(f.client.Context())
	svc := relay.New([]catalog.Provider{p}, credentials, services.RelayBudgets(all.Billing), services.RelayScreener(all.Security), 1)
	svc.TrustRoots(p.ID, upstream.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs)
	all.Relay = svc
}

func (f toolFixture) post(path, body string) *webtest.Response {
	return f.client.WithToken(f.token).WithHeader("Accept", "application/json").PostBody(path, "application/json", []byte(body))
}

func (f toolFixture) assertCall(t *testing.T, res *webtest.Response, status int) {
	t.Helper()
	res.AssertStatus(status).AssertHeader("X-AR-Credential", "own").AssertHeader("X-AR-Guard", "unscanned")
	id, err := strconv.ParseInt(res.Header.Get("X-AR-Call-ID"), 10, 64)
	if err != nil || id <= 0 {
		t.Fatalf("invalid call ID %q", res.Header.Get("X-AR-Call-ID"))
	}
	tests.InOrg(t, f.client.Context(), f.orgID)
	f.client.AssertDatabaseHas("calls", db.Values{
		"id": id, "org_id": f.orgID, "api_key_id": f.apiKeyID, "credential_source": "own",
		"provider_key_id": f.providerKeyID, "credential_revision": 1,
	})
}

func TestToolCallPassesThroughProviderResponses(t *testing.T) {
	for _, tc := range []struct {
		name              string
		status            int
		contentType, body string
	}{
		{"json", http.StatusCreated, "application/json; charset=utf-8", "{ \"result\": true }\n"},
		{"png", http.StatusOK, "image/png", "\x89PNG\r\n\x1a\n\xff\x00"},
		{"html", http.StatusOK, "text/html", "<script>window.providerScriptRan = true</script>"},
		{"provider 404", http.StatusNotFound, "text/plain", "provider missing"},
		{"provider 500", http.StatusInternalServerError, "text/plain", "provider failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newToolFixture(t)
			upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				args, err := io.ReadAll(r.Body)
				if err != nil || string(args) != `{"empty":"","q":"  spaced  "}` || r.URL.RawQuery != "" {
					t.Errorf("provider got args %q, query %q, error %v", args, r.URL.RawQuery, err)
				}
				if r.Header.Get("X-Api-Key") != testToolSecret || r.Header.Get("Authorization") != "" {
					t.Error("provider got unexpected credentials")
				}
				w.Header().Set("Content-Type", tc.contentType)
				if tc.contentType == "text/html" {
					w.Header().Add("Content-Security-Policy", "default-src *")
					w.Header().Add("Content-Security-Policy", "script-src *")
					w.Header().Set("X-Content-Type-Options", "provider-value")
				}
				w.Header().Add("X-Provider-Result", "one")
				w.Header().Add("X-Provider-Result", "two")
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer upstream.Close()
			f.useProvider(toolProvider(), upstream, toolCredentials(f.credential))
			res := f.post(toolPath+"?api_key=x&q=y", `{"q":"  spaced  ","empty":""}`)
			f.assertCall(t, res, tc.status)
			for name, want := range map[string]string{
				"Content-Security-Policy": "sandbox",
				"X-Content-Type-Options":  "nosniff",
			} {
				if values := res.Header.Values(name); len(values) != 1 || values[0] != want {
					t.Errorf("%s = %q, want only %q", name, values, want)
				}
			}
			if res.Body != tc.body || res.Header.Get("Content-Type") != tc.contentType {
				t.Errorf("response body %q, Content-Type %q", res.Body, res.Header.Get("Content-Type"))
			}
			if strings.Join(res.Header.Values("X-Provider-Result"), ",") != "one,two" {
				t.Error("provider header values were changed")
			}
			if strings.Contains(res.Body, testToolSecret) || strings.Contains(fmt.Sprint(res.Header), testToolSecret) {
				t.Error("response exposed the provider key")
			}
		})
	}
}

func TestToolCallAddsFixedRequestValues(t *testing.T) {
	f := newToolFixture(t)
	provider := toolProvider()
	provider.Tools[0].Headers = map[string]string{"X-Field-Mask": "places.id"}
	provider.Tools[0].Fixed = map[string]any{"async": false}
	calls := make(chan struct{}, 2)
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls <- struct{}{}
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != `{"async":false,"q":"coffee"}` {
			t.Error("provider received the wrong arguments")
		}
		if r.Header.Get("X-Field-Mask") != "places.id" || r.Header.Get("X-Caller-Only") != "" {
			t.Error("provider received the wrong request headers")
		}
		_, _ = io.WriteString(w, "{}")
	}))
	t.Cleanup(upstream.Close)
	f.useProvider(provider, upstream, toolCredentials(f.credential))
	res := f.client.WithToken(f.token).
		WithHeader("X-Field-Mask", "caller-value").
		WithHeader("X-Caller-Only", "caller-value").
		PostBody(toolPath, "application/json", []byte(`{"q":"coffee"}`))
	f.assertCall(t, res, http.StatusOK)
	assertToolError(t, f.post(toolPath, `{"q":"coffee","async":true}`), http.StatusUnprocessableEntity,
		"invalid_arguments", "unknown parameter (allowed: q, empty)")
	if len(calls) != 1 {
		t.Fatal("provider should only receive the valid call")
	}
}

func TestToolCallOmitsContentTypeAndStripsLargeQuery(t *testing.T) {
	// The Laravel test client's recorder commits headers before it sees the body.
	// Use a real server to exercise net/http's response sniffing.
	var app *laravel.App
	f := newToolFixture(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		buildServices := options.Services
		options.Services = func(env *config.Env, testApp *laravel.App) any {
			app = testApp
			return buildServices(env, testApp)
		}
	}))
	const body = "plain provider bytes"
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			t.Errorf("provider received caller query %q", r.URL.RawQuery)
		}
		w.Header()["Content-Type"] = nil // Omit the header on the provider wire too.
		_, _ = io.WriteString(w, body)
	}))
	defer upstream.Close()
	f.useProvider(toolProvider(), upstream, toolCredentials(f.credential))
	server := httptest.NewServer(app)
	defer server.Close()

	fields := make([]string, 1001)
	for i := range fields {
		fields[i] = "a" + strconv.Itoa(i) + "=1"
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL+toolPath+"?"+strings.Join(fields, "&"), strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+f.token)
	request.Header.Set("Content-Type", "application/json")
	res, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	got, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != http.StatusOK || string(got) != body {
		t.Fatalf("response status %d, body %q, read error %v", res.StatusCode, got, err)
	}
	if values, ok := res.Header["Content-Type"]; ok {
		t.Errorf("response should omit Content-Type, got %q", values)
	}
}

func assertToolError(t *testing.T, res *webtest.Response, status int, code, message string) {
	t.Helper()
	res.AssertStatus(status).AssertExactJSON(map[string]any{"error": map[string]string{"code": code, "message": message}})
	assertToolErrorHeaders(t, res, false)
}

func assertToolErrorHeaders(t *testing.T, res *webtest.Response, wantCallID bool) {
	t.Helper()
	if hasCallID := res.Header.Get("X-AR-Call-ID") != ""; hasCallID != wantCallID {
		t.Errorf("X-AR-Call-ID present = %t, want %t", hasCallID, wantCallID)
	}
	for name := range res.Header {
		if wantCallID && strings.EqualFold(name, "X-AR-Call-ID") {
			continue
		}
		if strings.HasPrefix(strings.ToLower(name), "x-ar-") {
			t.Errorf("error response carried %s", name)
		}
	}
}

func invalidToolRequestFixture(t *testing.T, provider catalog.Provider) (toolFixture, *httptest.Server) {
	t.Helper()
	f := newToolFixture(t)
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("invalid request reached the provider")
	}))
	t.Cleanup(upstream.Close)
	f.useProvider(provider, upstream, toolCredentials(f.credential))
	return f, upstream
}

func TestToolCallReturnsSameBodyForToolLookupFailures(t *testing.T) {
	f, upstream := invalidToolRequestFixture(t, toolProvider())

	unknownProvider := f.post("/v1/tools/unknown/search", "{}")
	unknownTool := f.post("/v1/tools/demo/unknown", "{}")
	p := toolProvider()
	p.Approval.BYOK = catalog.BYOKDenied
	f.useProvider(p, upstream, toolCredentials(f.credential))
	unapproved := f.post(toolPath, "{}")
	for _, res := range []*webtest.Response{unknownProvider, unknownTool, unapproved} {
		assertToolError(t, res, http.StatusNotFound, "tool_not_found", "No such tool.")
		if res.Body != unknownProvider.Body {
			t.Error("tool lookup failures returned different bodies")
		}
	}
}

func TestToolCallRejectsInvalidArguments(t *testing.T) {
	f, _ := invalidToolRequestFixture(t, toolProvider())
	_, otherOrg := tests.VerifiedUser(t, f.client)
	for _, tc := range []struct{ body, message string }{
		{`{"q":42}`, `invalid parameter "q"`},
		{fmt.Sprintf(`{"org_id":%d}`, otherOrg), "unknown parameter (allowed: q, empty)"},
		{`{"` + strings.Repeat("x", 10_000) + `":true}`, "unknown parameter (allowed: q, empty)"},
		{"[]", "invalid arguments"},
		{"null", "invalid arguments"},
		{"{", "invalid arguments"},
	} {
		assertToolError(t, f.post(toolPath, tc.body), http.StatusUnprocessableEntity, "invalid_arguments", tc.message)
	}
}

func TestToolCallTruncatesArgumentErrorDetailAtUTF8Boundary(t *testing.T) {
	p := toolProvider()
	p.Tools[0].Params = []catalog.Param{{Name: strings.Repeat("界", 200), Type: catalog.ParamString}}
	f, _ := invalidToolRequestFixture(t, p)
	prefix := "unknown parameter (allowed: "
	detail := prefix + strings.Repeat("界", (300-len(prefix))/len("界"))
	if !utf8.ValidString(detail) || len(detail) >= 300 {
		t.Fatal("bad UTF-8 test boundary")
	}
	assertToolError(t, f.post(toolPath, `{"unknown":true}`), http.StatusUnprocessableEntity, "invalid_arguments", detail)
}

func TestToolCallRequiresValidAPIKey(t *testing.T) {
	f, _ := invalidToolRequestFixture(t, toolProvider())
	assertToolError(t, f.client.PostJSON(toolPath, nil), http.StatusUnauthorized, "missing_api_key", "Missing API key.")
	assertToolError(t, f.client.WithToken("invalid").PostJSON(toolPath, nil), http.StatusUnauthorized, "invalid_api_key", "Invalid API key. It may have been disabled or deleted, or have expired.")
}

func TestToolCallRejectsOversizedRequest(t *testing.T) {
	f, _ := invalidToolRequestFixture(t, toolProvider())
	assertToolErrorHeaders(t, f.post(toolPath, strings.Repeat(" ", 2<<20+1)).AssertStatus(http.StatusRequestEntityTooLarge), false)
}

func TestToolCallRejectsPUT(t *testing.T) {
	f, _ := invalidToolRequestFixture(t, toolProvider())
	f.client.WithToken(f.token).PutJSON(toolPath, nil).AssertStatus(http.StatusMethodNotAllowed)
}

func TestToolCallRelayErrors(t *testing.T) {
	type relaySetup struct {
		provider    catalog.Provider
		credentials relay.Credentials
		upstream    *httptest.Server
	}

	for _, tc := range []struct {
		status        int
		code, message string
		retryAfter    string
		wantCallID    bool
		provider      func(http.ResponseWriter, *http.Request, context.CancelFunc)
		setup         func(*relaySetup)
	}{
		{
			status:  http.StatusServiceUnavailable,
			code:    "tool_unavailable",
			message: "This tool can't be called right now.",
			setup: func(s *relaySetup) {
				s.provider.Tools[0].Pricing.Price = nil
			},
		},
		{
			status:     http.StatusServiceUnavailable,
			code:       "busy",
			message:    "Too many calls right now. Retry shortly.",
			retryAfter: "1",
			setup: func(s *relaySetup) {
				s.credentials = toolCredentials(func(ctx context.Context, _ int64, _ string) (relay.Credential, error) {
					<-ctx.Done()
					return relay.Credential{}, ctx.Err()
				})
			},
		},
		{
			status:     http.StatusTooManyRequests,
			code:       "too_many_calls",
			message:    "This workspace has too many calls running. Retry when one of them finishes.",
			retryAfter: "1",
			setup: func(s *relaySetup) {
				s.credentials = toolCredentials(func(context.Context, int64, string) (relay.Credential, error) {
					return relay.Credential{}, relay.ErrTooManyCalls
				})
			},
		},
		{
			status:  http.StatusForbidden,
			code:    "credential_required",
			message: "Someone in the workspace must connect this provider first: http://localhost/tools/demo/search?workspace={org}",
			setup: func(s *relaySetup) {
				s.credentials = toolCredentials(func(context.Context, int64, string) (relay.Credential, error) {
					return relay.Credential{}, relay.ErrNoCredential
				})
			},
			wantCallID: true,
		},
		{
			status:     http.StatusGatewayTimeout,
			code:       "provider_timeout",
			wantCallID: true,
			message:    "The provider didn't answer in time.",
			provider: func(_ http.ResponseWriter, r *http.Request, _ context.CancelFunc) {
				select {
				case <-r.Context().Done():
				case <-time.After(time.Second):
				}
			},
			setup: func(s *relaySetup) {
				s.provider.Tools[0].Timeout = 150 * time.Millisecond
			},
		},
		{
			status:     http.StatusBadGateway,
			code:       "provider_unreachable",
			wantCallID: true,
			message:    "The provider couldn't be reached.",
			setup: func(s *relaySetup) {
				s.upstream.Close()
			},
		},
		{
			status:     http.StatusBadGateway,
			code:       "provider_response_too_large",
			wantCallID: true,
			message:    "The provider's answer was too large.",
			provider: func(w http.ResponseWriter, _ *http.Request, _ context.CancelFunc) {
				_, _ = io.Copy(w, strings.NewReader(strings.Repeat("x", 10<<20+1)))
			},
		},
		{
			status:     http.StatusBadGateway,
			code:       "provider_response_unreadable",
			wantCallID: true,
			message:    "The provider's answer was in an encoding we can't read.",
			provider: func(w http.ResponseWriter, _ *http.Request, _ context.CancelFunc) {
				w.Header().Set("Content-Encoding", "unsupported")
				_, _ = io.WriteString(w, "unreadable")
			},
		},
		{
			status:     499,
			code:       "canceled",
			wantCallID: true,
			message:    "The request was canceled.",
			provider: func(_ http.ResponseWriter, _ *http.Request, cancel context.CancelFunc) {
				cancel()
			},
		},
	} {
		t.Run(tc.code, func(t *testing.T) {
			f := newToolFixture(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.provider == nil {
					t.Error("request should not reach the provider")
					return
				}
				tc.provider(w, r, cancel)
			}))
			defer upstream.Close()
			s := relaySetup{toolProvider(), toolCredentials(f.credential), upstream}
			if tc.setup != nil {
				tc.setup(&s)
			}
			f.useProvider(s.provider, upstream, s.credentials)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, toolPath, nil)
			req.Header.Set("Accept", "application/json")
			res := f.client.WithToken(f.token).Do(req)
			message := strings.ReplaceAll(tc.message, "{org}", strconv.FormatInt(f.orgID, 10))
			res.AssertStatus(tc.status).AssertExactJSON(map[string]any{"error": map[string]string{"code": tc.code, "message": message}})
			assertToolErrorHeaders(t, res, tc.wantCallID)
			if tc.retryAfter != "" {
				res.AssertHeader("Retry-After", tc.retryAfter)
			}
		})
	}
}

func TestToolCallEmptyBodyAndUnexpectedFailure(t *testing.T) {
	f := newToolFixture(t)
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		args, err := io.ReadAll(r.Body)
		if err != nil || string(args) != "{}" {
			t.Errorf("empty body became %q, error %v", args, err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer upstream.Close()
	f.useProvider(toolProvider(), upstream, toolCredentials(f.credential))
	f.assertCall(t, f.post(toolPath, ""), http.StatusNoContent)

	failure := errors.New("test credential lookup failed")
	f.useProvider(toolProvider(), upstream, toolCredentials(func(context.Context, int64, string) (relay.Credential, error) {
		return relay.Credential{}, failure
	}))
	res := f.post(toolPath, "{}").AssertStatus(http.StatusInternalServerError)
	assertToolErrorHeaders(t, res, false)
	if !errors.Is(res.Cause, failure) || len(res.Reported) == 0 {
		t.Error("unexpected relay failure was not reported")
	}
}

type observedToolCredentials struct {
	relay.Credentials
	reported chan error
}

func (c observedToolCredentials) ReportUse(ctx context.Context, orgID int64, cred relay.Credential, status catalog.KeyStatus) error {
	err := c.Credentials.ReportUse(ctx, orgID, cred, status)
	c.reported <- err
	return err
}

func TestToolCallWithStoredProviderKey(t *testing.T) {
	for _, tc := range []struct {
		status int
		state  string
	}{{http.StatusOK, "active"}, {http.StatusUnauthorized, "invalid"}} {
		t.Run(tc.state, func(t *testing.T) {
			f := newToolFixture(t)
			svc := services.From(f.client.Context())
			provider, ok := svc.Catalog.Provider("exa")
			if !ok || !provider.OwnKeyAllowed() {
				t.Fatal("expected an approved Exa provider")
			}
			upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer "+testToolSecret || r.URL.Path != "/answer" {
					t.Error("request did not use the stored Exa credential")
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, `{"answer":"ok"}`)
			}))
			defer upstream.Close()
			reported := make(chan error, 1)
			f.useProvider(provider, upstream, observedToolCredentials{services.RelayCredentials(svc.Accounts, svc.Linking), reported})
			res := f.post("/v1/tools/exa/answer", `{"query":"test question"}`)
			select {
			case err := <-reported:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("key-use report did not finish")
			}
			f.assertCall(t, res, tc.status)
			res.AssertExactJSON(map[string]string{"answer": "ok"})
			tests.InOrg(t, f.client.Context(), f.orgID)
			f.client.AssertDatabaseHas("provider_keys", db.Values{"org_id": f.orgID, "provider_id": provider.ID, "state": tc.state})
		})
	}
}
