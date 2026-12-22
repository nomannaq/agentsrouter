package oauth

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
)

const (
	appID     = "https://app.example.com/client.json"
	ours      = "https://api.example.org/v1/mcp"
	issuer    = "https://app.example.org"
	challenge = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
)

func TestIsPublic(t *testing.T) {
	for _, ip := range []string{"1.1.1.1", "160.79.104.10", "2606:4700::1111", "2a00:1450:4001:82a::200e"} {
		if !isPublic(netip.MustParseAddr(ip)) {
			t.Errorf("%s is refused, want allowed", ip)
		}
	}
	for _, ip := range []string{
		"127.0.0.1", "10.0.0.5", "172.16.0.1", "192.168.1.1", "169.254.169.254", "0.0.0.0", "0.1.2.3",
		"100.64.0.1", "100.100.100.200", "192.0.0.192", "198.18.0.1", "224.0.0.1", "240.0.0.1", "255.255.255.255",
		"::", "::1", "fe80::1", "fc00::1", "fd00:ec2::254", "ff02::1",
		"::ffff:127.0.0.1", "::ffff:169.254.169.254", "::127.0.0.1",
		"64:ff9b::7f00:1", "64:ff9b:1::a00:1", "2002:7f00:1::", "2001:0:7f00:1::", "2001:db8::1",
	} {
		if isPublic(netip.MustParseAddr(ip)) {
			t.Errorf("%s is allowed, want refused", ip)
		}
	}
}

// The real dialer, with names and addresses that lead inside.
func TestTheFetcherStaysOutOfPrivateNetworks(t *testing.T) {
	called := false
	inside := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer inside.Close()
	port := inside.URL[strings.LastIndex(inside.URL, ":"):]

	for _, address := range []string{
		"https://127.0.0.1/client.json", "https://localhost/client.json", "https://127.0.0.1" + port + "/client.json",
		"https://[::1]/client.json", "https://[::ffff:127.0.0.1]/client.json", "https://169.254.169.254/latest/meta-data",
		"https://2130706433/client.json", "https://1.1.1.1:8443/client.json",
	} {
		_, err := New().fetch(t.Context(), address)
		if err == nil {
			t.Errorf("%s was fetched", address)
		}
		// 2130706433 is 127.0.0.1 in disguise. Some systems don't resolve it at all.
		if !errors.Is(err, errNotPublic) && !strings.Contains(address, "2130706433") {
			t.Errorf("%s: %v, want errNotPublic", address, err)
		}
	}
	if called {
		t.Error("the inside server was reached")
	}
}

func TestDocumentURL(t *testing.T) {
	for _, id := range []string{
		appID, "https://claude.ai/oauth/claude-code-client-metadata", "https://app.example.com:8443/a/b.json",
	} {
		if _, ok := documentURL(id); !ok {
			t.Errorf("%s is refused, want allowed", id)
		}
	}
	for _, id := range []string{
		"", "client-123", "http://app.example.com/client.json", "https://app.example.com", "https://app.example.com/",
		"https://app.example.com/client.json#x", "https://app.example.com/client.json?x=1", "https://user@app.example.com/client.json",
		"https://app.example.com/../client.json", "https://app.example.com/a/./client.json", "https://app.example.com/%2e%2e/client.json",
		"https://аpp.example.com/client.json", "https://app.example.com/client .json", "https:///client.json",
		"https://app.example.com/" + strings.Repeat("a", maxClientID), "file:///etc/passwd",
	} {
		if _, ok := documentURL(id); ok {
			t.Errorf("%q is allowed, want refused", id)
		}
	}
}

func TestParseDocument(t *testing.T) {
	doc := func(extra string) string {
		return `{"client_id":"` + appID + `","client_name":"Claude","redirect_uris":["https://app.example.com/cb"]` + extra + `}`
	}
	for name, body := range map[string]string{
		"nothing about authentication": doc(""),
		"none":                         doc(`,"token_endpoint_auth_method":"none"`),
		// ChatGPT prefers a signature and can do without.
		"prefers another, can do none": doc(`,"token_endpoint_auth_method":"private_key_jwt","token_endpoint_auth_methods_supported":["none","private_key_jwt"]`),
	} {
		client, err := parseDocument(appID, []byte(body))
		if err != nil || client.Name != "Claude" || client.ID != appID {
			t.Errorf("%s: %+v, %v", name, client, err)
		}
	}
	for name, body := range map[string]string{
		"not JSON":          "<html>",
		"another app's":     strings.Replace(doc(""), "client.json", "other.json", 1),
		"no name":           strings.Replace(doc(""), "Claude", " ", 1),
		"long name":         strings.Replace(doc(""), "Claude", strings.Repeat("a", 101), 1),
		"hidden characters": strings.Replace(doc(""), "Claude", `Claude\u202eevil`, 1),
		"line break":        strings.Replace(doc(""), "Claude", `Claude\nby Anthropic`, 1),
		"zero-width":        strings.Replace(doc(""), "Claude", `Cla\u200bude`, 1),
		"no return address": `{"client_id":"` + appID + `","client_name":"Claude"}`,
		"needs a signature": doc(`,"token_endpoint_auth_method":"private_key_jwt"`),
		"can't do without":  doc(`,"token_endpoint_auth_methods_supported":["private_key_jwt"]`),
		"needs a secret":    doc(`,"token_endpoint_auth_method":"client_secret_basic"`),
	} {
		_, err := parseDocument(appID, []byte(body))
		if refusal, ok := AsError(err); !ok || refusal.Code != CodeInvalidClient {
			t.Errorf("%s: %v, want invalid_client", name, err)
		}
	}
}

func TestAllows(t *testing.T) {
	client := Client{redirectURIs: []string{
		"https://app.example.com/cb", "http://localhost/callback", "http://127.0.0.1/callback", "http://[::1]:9/callback",
		"javascript:alert(1)", "myapp://callback", "http://app.example.com/cb",
	}}
	for _, uri := range []string{
		"https://app.example.com/cb", "http://localhost:3118/callback", "http://localhost/callback",
		"http://127.0.0.1:50000/callback", "http://[::1]:3118/callback",
	} {
		if !client.Allows(uri) {
			t.Errorf("%s is refused, want allowed", uri)
		}
	}
	for _, uri := range []string{
		"", "https://app.example.com/cb/", "https://app.example.com/CB", "https://app.example.com:443/cb", "https://app.example.com/cb?x=1",
		"https://app.example.com/cb#x", "https://evil.example.com/cb", "https://app.example.com.evil.com/cb",
		"https://app.example.com@evil.com/cb", "http://localhost:3118/other", "http://localhost.evil.com/callback",
		"https://localhost:3118/callback", "http://127.0.0.2:3118/callback", "http://user@localhost:3118/callback",
		// Registered, but never safe to send anyone to.
		"javascript:alert(1)", "myapp://callback", "http://app.example.com/cb",
	} {
		if client.Allows(uri) {
			t.Errorf("%q is allowed, want refused", uri)
		}
	}
}

func TestIsResource(t *testing.T) {
	for _, asked := range []string{"", ours, ours + "/", "HTTPS://API.example.org/v1/mcp"} {
		if !IsResource(asked, ours) {
			t.Errorf("%q is refused, want allowed", asked)
		}
	}
	for _, asked := range []string{
		"https://api.example.org", "https://api.example.org/v1", "https://evil.example.org/v1/mcp", "http://api.example.org/v1/mcp",
		ours + "?x=1", ours + "#x", "https://u@api.example.org/v1/mcp", "://",
	} {
		if IsResource(asked, ours) {
			t.Errorf("%q is allowed, want refused", asked)
		}
	}
}

func testService(t *testing.T, handler http.HandlerFunc) *Service {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	svc := New()
	svc.UseServer(server.Listener.Addr().String(), server.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs)

	return svc
}

func serveDocument(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = io.WriteString(w, `{"client_id":"`+appID+`","client_name":"Claude","redirect_uris":["https://app.example.com/cb?from=us","http://localhost/callback"]}`)
}

func validRequest() url.Values {
	return url.Values{
		"client_id": {appID}, "redirect_uri": {"https://app.example.com/cb?from=us"}, "response_type": {"code"},
		"code_challenge": {challenge}, "code_challenge_method": {"S256"}, "state": {"a b&c"}, "resource": {ours},
	}
}

func TestAuthorize(t *testing.T) {
	svc := testService(t, serveDocument)
	got, err := svc.Authorize(t.Context(), validRequest(), ours)
	if err != nil {
		t.Fatal(err)
	}
	if got.Client.Name != "Claude" || got.Client.Host != "app.example.com" || got.ReturnHost() != "app.example.com" || got.Local() {
		t.Errorf("authorization = %+v", got)
	}

	answer, err := url.Parse(got.Allowed(issuer, "the-code"))
	if err != nil {
		t.Fatal(err)
	}
	query := answer.Query()
	if answer.Host != "app.example.com" || query.Get("from") != "us" || query.Get("code") != "the-code" || query.Get("state") != "a b&c" || query.Get("iss") != issuer {
		t.Errorf("answer = %s", answer)
	}
	refused, _ := url.Parse(got.Refused(issuer, &Error{CodeAccessDenied, "No."}))
	query = refused.Query()
	if query.Get("error") != "access_denied" || query.Get("state") != "a b&c" || query.Get("iss") != issuer || query.Has("code") {
		t.Errorf("refusal = %s", refused)
	}

	local := validRequest()
	local.Set("redirect_uri", "http://localhost:3118/callback")
	if got, err := svc.Authorize(t.Context(), local, ours); err != nil || !got.Local() {
		t.Errorf("local app = %+v, %v", got, err)
	}
}

func TestAuthorizeRefusals(t *testing.T) {
	svc := testService(t, serveDocument)
	for name, tc := range map[string]struct {
		change    func(url.Values)
		code      string
		appIsTold bool
	}{
		"no app":           {func(v url.Values) { v.Del("client_id") }, CodeInvalidClient, false},
		"other return":     {func(v url.Values) { v.Set("redirect_uri", "https://evil.example.com/cb") }, CodeInvalidRequest, false},
		"no return":        {func(v url.Values) { v.Del("redirect_uri") }, CodeInvalidRequest, false},
		"two returns":      {func(v url.Values) { v.Add("redirect_uri", "https://evil.example.com/cb") }, CodeInvalidRequest, false},
		"two states":       {func(v url.Values) { v.Add("state", "x") }, CodeInvalidRequest, false},
		"token in address": {func(v url.Values) { v.Set("response_type", "token") }, CodeUnsupportedResponseType, true},
		"fragment answer":  {func(v url.Values) { v.Set("response_mode", "fragment") }, CodeInvalidRequest, true},
		"no challenge":     {func(v url.Values) { v.Del("code_challenge") }, CodeInvalidRequest, true},
		"plain challenge":  {func(v url.Values) { v.Set("code_challenge_method", "plain") }, CodeInvalidRequest, true},
		"no method":        {func(v url.Values) { v.Del("code_challenge_method") }, CodeInvalidRequest, true},
		"padded challenge": {func(v url.Values) { v.Set("code_challenge", challenge+"=") }, CodeInvalidRequest, true},
		"short challenge":  {func(v url.Values) { v.Set("code_challenge", challenge[1:]) }, CodeInvalidRequest, true},
		"other server":     {func(v url.Values) { v.Set("resource", "https://evil.example.com/mcp") }, CodeInvalidTarget, true},
	} {
		values := validRequest()
		tc.change(values)
		got, err := svc.Authorize(t.Context(), values, ours)
		refusal, ok := AsError(err)
		if !ok || refusal.Code != tc.code {
			t.Errorf("%s: %v, want %s", name, err, tc.code)
		}
		if (got.RedirectURI != "") != tc.appIsTold {
			t.Errorf("%s: return address %q, want one: %v", name, got.RedirectURI, tc.appIsTold)
		}
	}
}

func TestUnreadableDocuments(t *testing.T) {
	for name, handler := range map[string]http.HandlerFunc{
		"missing": http.NotFound,
		// To a document that would be fine at the address the app gave.
		"redirect": func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/other.json" {
				http.Redirect(w, r, "https://app.example.com/other.json", http.StatusFound)
				return
			}
			serveDocument(w, r)
		},
		"web page": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, "{}")
		},
		"too large": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, strings.Repeat(" ", maxDocument+1))
		},
	} {
		_, err := testService(t, handler).client(t.Context(), appID)
		if refusal, ok := AsError(err); !ok || refusal.Code != CodeInvalidClient || !strings.Contains(refusal.Description, "app.example.com") {
			t.Errorf("%s: %v, want invalid_client naming the host", name, err)
		}
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := testService(t, serveDocument).client(ctx, appID); err == nil {
		t.Error("a cancelled request returned an app")
	}
}
