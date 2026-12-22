package injectors

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"syscall"
	"testing"

	"app/internal/catalog"
)

const secret = "sk-test-0123456789"

func provider(auth catalog.Auth) catalog.Provider {
	return catalog.Provider{ID: "demo", BaseURL: "https://api.example.org/v1", Auth: auth}
}

func request(t *testing.T, rawURL string) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, rawURL, strings.NewReader(`{"q":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "application/json")
	return req
}

// occurrences counts the secret across every header value and the raw query.
func occurrences(req *http.Request) int {
	n := strings.Count(req.URL.RawQuery, secret)
	for _, values := range req.Header {
		for _, v := range values {
			n += strings.Count(v, secret)
		}
	}
	return n
}

func TestApply(t *testing.T) {
	for _, tc := range []struct {
		auth  catalog.Auth
		check func(*http.Request) bool
	}{
		{catalog.Auth{Type: catalog.AuthBearer}, func(r *http.Request) bool {
			return r.Header.Get("Authorization") == "Bearer "+secret
		}},
		{catalog.Auth{Type: catalog.AuthHeader, Name: "x-api-key"}, func(r *http.Request) bool {
			return r.Header.Get("X-Api-Key") == secret
		}},
		{catalog.Auth{Type: catalog.AuthHeader, Name: "Authorization"}, func(r *http.Request) bool {
			return r.Header.Get("Authorization") == secret
		}},
		{catalog.Auth{Type: catalog.AuthQuery, Name: "api_key"}, func(r *http.Request) bool {
			return r.URL.Query().Get("api_key") == secret
		}},
	} {
		t.Run(string(tc.auth.Type)+" "+tc.auth.Name, func(t *testing.T) {
			req := request(t, "https://api.example.org/v1/find?q=a+b&n=2")
			if err := Apply(req, provider(tc.auth), []byte(secret)); err != nil {
				t.Fatal(err)
			}
			if !tc.check(req) || occurrences(req) != 1 {
				t.Fatalf("key not placed exactly once: header %v, query %q", req.Header, req.URL.RawQuery)
			}
			q := req.URL.Query()
			if req.Method != http.MethodPost || req.URL.Path != "/v1/find" || q.Get("q") != "a b" || q.Get("n") != "2" ||
				req.Header.Get("Accept") != "application/json" {
				t.Fatalf("request changed beyond the key: %s %s %v", req.Method, req.URL.Path, req.Header)
			}
		})
	}
}

func TestApplyRefuses(t *testing.T) {
	query := provider(catalog.Auth{Type: catalog.AuthQuery, Name: "api_key"})
	for _, tc := range []struct {
		name   string
		url    string
		host   string
		p      catalog.Provider
		secret string
		want   error
	}{
		{"http", "http://api.example.org/v1/find", "", query, secret, ErrWrongOrigin},
		{"other host", "https://evil.example.com/v1/find", "", query, secret, ErrWrongOrigin},
		{"lookalike host", "https://api.example.org.evil.com/v1/find", "", query, secret, ErrWrongOrigin},
		{"other port", "https://api.example.org:8443/v1/find", "", query, secret, ErrWrongOrigin},
		{"user info", "https://u:p@api.example.org/v1/find", "", query, secret, ErrWrongOrigin},
		{"host header", "https://api.example.org/v1/find", "evil.example.com", query, secret, ErrWrongOrigin},
		{"empty secret", "https://api.example.org/v1/find", "", query, "", ErrBadSecret},
		{"space", "https://api.example.org/v1/find", "", query, "sk test", ErrBadSecret},
		{"newline", "https://api.example.org/v1/find", "", query, "sk\r\nX-Evil: 1", ErrBadSecret},
		{"not utf8", "https://api.example.org/v1/find", "", query, "sk\xff", ErrBadSecret},
		{"too long", "https://api.example.org/v1/find", "", query, strings.Repeat("k", 4097), ErrBadSecret},
		{"param taken", "https://api.example.org/v1/find?api_key=caller", "", query, secret, ErrParamTaken},
		{"bad query", "https://api.example.org/v1/find?a=%zz", "", query, secret, ErrBadQuery},
		{"unknown auth", "https://api.example.org/v1/find", "", provider(catalog.Auth{Type: "unsupported"}), secret, ErrUnknownAuth},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := request(t, tc.url)
			req.Host = tc.host
			before := req.URL.String()
			err := Apply(req, tc.p, []byte(tc.secret))
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.secret != "" && strings.Contains(fmt.Sprintf("%v %+v", err, err), tc.secret) {
				t.Fatal("error contains the secret")
			}
			if req.URL.String() != before || req.Header.Get("Authorization") != "" {
				t.Fatal("refused request was changed")
			}
		})
	}
}

// TestCatalogProviders applies a key to a request for every provider's base
// URL and key check, so every auth the catalog accepts is one Apply can place.
func TestCatalogProviders(t *testing.T) {
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range c.Providers() {
		if p.Auth.Type == catalog.AuthBasic {
			// Basic is encoded in the header and checked by TestApplyBasic.
			continue
		}
		urls := []string{p.BaseURL + "/x"}
		if u := p.KeyCheckURL(); u != "" {
			urls = append(urls, u)
		}
		for _, u := range urls {
			req := request(t, u)
			if err := Apply(req, p, []byte(secret)); err != nil {
				t.Errorf("%s %s: %v", p.ID, u, err)
				continue
			}
			if occurrences(req) != 1 {
				t.Errorf("%s %s: key not placed exactly once", p.ID, u)
			}
		}
	}
}

func TestApplyBasic(t *testing.T) {
	for _, tc := range []struct {
		mode                      catalog.BasicSecret
		input, username, password string
		valid                     bool
	}{
		{catalog.BasicPair, "fixture:example:more", "fixture", "example:more", true},
		{catalog.BasicPair, "fixture", "", "", false},
		{catalog.BasicPair, ":fixture", "", "", false},
		{catalog.BasicPair, "fixture:", "", "", false},
		{catalog.BasicUsername, "fixture", "fixture", "", true},
		{catalog.BasicUsername, "fixture:more", "", "", false},
		{catalog.BasicPassword, "fixture:more", "", "fixture:more", true},
	} {
		p := provider(catalog.Auth{Type: catalog.AuthBasic, Secret: tc.mode})
		req := request(t, p.BaseURL+"/test")
		err := Apply(req, p, []byte(tc.input))
		if !tc.valid {
			if !errors.Is(err, ErrBadSecret) || strings.Contains(err.Error(), tc.input) || req.Header.Get("Authorization") != "" {
				t.Error("malformed Basic credential was not safely rejected")
			}
			continue
		}
		username, password, ok := req.BasicAuth()
		if err != nil || !ok || username != tc.username || password != tc.password {
			t.Errorf("Basic mode %s used the wrong credentials", tc.mode)
		}
	}
}

func TestRedact(t *testing.T) {
	// A real Client.Do failure: nothing listens on port 1.
	req := request(t, "https://u:p@127.0.0.1:1/v1/find?q=1&api_key="+secret+"#f")
	_, err := http.DefaultClient.Do(req) //nolint:bodyclose // the request fails, there is no body
	if err == nil || !strings.Contains(err.Error(), secret) {
		t.Fatalf("test premise: Client.Do error shows the query, got %v", err)
	}
	got := Redact(err)
	if strings.Contains(got.Error(), secret) || strings.Contains(got.Error(), "u:p") {
		t.Fatalf("not redacted: %v", got)
	}
	if want := `Post "https://127.0.0.1:1/v1/find": `; !strings.HasPrefix(got.Error(), want) {
		t.Fatalf("got %q, want prefix %q", got, want)
	}
	if !errors.Is(got, syscall.ECONNREFUSED) {
		t.Fatalf("inner error lost: %v", got)
	}
	other := errors.New("plain")
	if !errors.Is(Redact(other), other) || Redact(nil) != nil {
		t.Fatal("non-url errors must pass through")
	}
}
