package catalog

import (
	"slices"
	"strings"
	"testing"
)

func TestKeyCheckResult(t *testing.T) {
	plain := KeyCheck{}
	field := KeyCheck{Require: "account.id"}
	keenable := KeyCheck{Forbidden: KeyCheckError{Field: "code", Code: "credentials_forbidden"}}
	scrapegraph := KeyCheck{Forbidden: KeyCheckError{Field: "error.type", Code: "auth_invalid_key"}}
	for _, tc := range []struct {
		check  KeyCheck
		status int
		body   string
		want   KeyStatus
	}{
		{plain, 200, `{}`, KeyUnknown},
		{plain, 204, ``, KeyUnknown},
		{plain, 401, `{}`, KeyRejected},
		{plain, 403, `{}`, KeyUnknown},
		{keenable, 403, `{"code":"credentials_forbidden"}`, KeyRejected},
		{keenable, 403, `{"code":"access_denied"}`, KeyUnknown},
		{keenable, 403, `{"code":{"value":"credentials_forbidden"}}`, KeyUnknown},
		{keenable, 403, `{"code":"credentials_forbidden"} {}`, KeyUnknown},
		{keenable, 502, `{"code":"credentials_forbidden"}`, KeyUnknown},
		{scrapegraph, 403, `{"error":{"type":"auth_invalid_key"}}`, KeyRejected},
		{scrapegraph, 403, `{"type":"auth_invalid_key"}`, KeyUnknown},
		{scrapegraph, 403, `<html>Access denied</html>`, KeyUnknown},
		{plain, 302, ``, KeyUnknown}, // a redirect to a login page is not acceptance
		{plain, 400, `{}`, KeyUnknown},
		{plain, 429, `{}`, KeyUnknown},
		{plain, 500, `{}`, KeyUnknown},
		{field, 200, `{"account":{"id":7}}`, KeyValid},
		{field, 200, `{"account":{"id":""}}`, KeyValid},
		{field, 200, `{"account":null}`, KeyUnknown}, // keenable without a key
		{field, 200, `{"account":{"id":null}}`, KeyUnknown},
		{field, 200, `{"account":[1]}`, KeyUnknown},
		{field, 200, `not json`, KeyUnknown},
		{field, 200, `{"account":{"id":7}} {}`, KeyUnknown},
		{field, 401, `{"account":{"id":7}}`, KeyRejected},
	} {
		if got := tc.check.Result(tc.status, []byte(tc.body)); got != tc.want {
			t.Errorf("Require %q, %d %s: got %s, want %s", tc.check.Require, tc.status, tc.body, got, tc.want)
		}
	}
}

func TestKeyCheckValidation(t *testing.T) {
	check := "key_check: {method: GET, path: /account, require: account.id, source: https://example.org/docs, checked_at: 2020-01-01}\ntools:"
	base := strings.Replace(valid, "tools:", check, 1)
	c, err := load(fixture(base))
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := c.Provider("demo"); p.KeyCheckURL() != "https://example.org/v1/account" {
		t.Errorf("KeyCheckURL = %q", p.KeyCheckURL())
	}
	sameOrigin := strings.Replace(base, "{method", "{base_url: https://example.org, method", 1)
	if c, err := load(fixture(sameOrigin)); err != nil {
		t.Errorf("same origin: %v", err)
	} else if p, _ := c.Provider("demo"); p.KeyCheckURL() != "https://example.org/account" {
		t.Errorf("same-origin KeyCheckURL = %q", p.KeyCheckURL())
	}

	sibling := strings.Replace(base, "base_url: https://example.org/v1", "base_url: https://www.example.org/v1", 1)
	sibling = strings.Replace(sibling, "{method", "{base_url: https://api.example.org, method", 1)
	if _, err := load(fixture(sibling)); err == nil {
		t.Error("accepted a different host on the same domain")
	}
	for _, tc := range []struct{ from, to string }{
		{"method: GET", "method: PUT"},
		{"path: /account", "path: account"},
		{"path: /account", "path: /a/{id}"},
		{"path: /account", "path: /a?x=1"},
		{"path: /account", "path: /a/../b"},
		{"require: account.id, ", ""},
		{"require: account.id", "require: '1x'"},
		{"{method", "{require_alternate: '1x', method"},
		{"{method", "{require_alternate: account.id, method"},
		{"source: https://example.org/docs", "source: http://example.org/docs"},
		{"checked_at: 2020-01-01", "checked_at: 9999-01-01"},
		{"checked_at: 2020-01-01", "checked_at: ''"},
		{"{method", "{base_url: https://evil.example.com, method"},
		{"{method", "{base_url: https://example.org.evil.com, method"},
		{"{method", "{base_url: http://example.org, method"},
		{"{method", "{base_url: https://example.org:8443, method"},
		{"{method", "{content_type: text/plain, method"},
		{"{method", "{forbidden: {field: code}, method"},
		{"{method", "{forbidden: {code: revoked}, method"},
		{"{method", "{forbidden: {field: '1x', code: revoked}, method"},
		{"{method", "{base_url: https://example.org/, method"},
		{"{method", "{body: {a: 1}, method"},
	} {
		if _, err := load(fixture(strings.Replace(base, tc.from, tc.to, 1))); err == nil {
			t.Errorf("%q -> %q: accepted", tc.from, tc.to)
		}
	}
}

// TestKeyChecks pins which providers have a free key check. Each comes from the
// provider's own docs saying the call is free: see docs/provider-verification.md.
func TestKeyChecks(t *testing.T) {
	c := embedded(t)
	var got []string
	for id, p := range c.providers {
		if p.KeyCheck != nil {
			got = append(got, id+" "+string(p.KeyCheck.Method)+" "+p.KeyCheckURL())
		}
	}
	slices.Sort(got)
	want := []string{
		"aiark GET https://api.ai-ark.com/api/developer-portal/v1/payments/credits",
		"airscale POST https://api.airscale.io/v1/credits",
		"hunter GET https://api.hunter.io/v2/usage",
		"keenable GET https://api.keenable.ai/v1/billing",
		"numlookupapi GET https://api.numlookupapi.com/v1/status",
		"scrapegraphai GET https://v2-api.scrapegraphai.com/api/credits",
		"search1api GET https://api.search1api.com/usage",
		"serpapi GET https://serpapi.com/account.json",
	}
	if !slices.Equal(got, want) {
		t.Errorf("key checks:\n got %q\nwant %q", got, want)
	}
	for _, tc := range []struct {
		id          string
		contentType string
		forbidden   KeyCheckError
	}{
		{id: "aiark", contentType: "application/json"},
		{id: "airscale", contentType: "application/json"},
		{id: "keenable", forbidden: KeyCheckError{Field: "code", Code: "credentials_forbidden"}},
		{id: "scrapegraphai", forbidden: KeyCheckError{Field: "error.type", Code: "auth_invalid_key"}},
	} {
		p, ok := c.Provider(tc.id)
		if !ok || p.KeyCheck == nil {
			t.Errorf("%s: missing key check", tc.id)
			continue
		}
		if p.KeyCheck.ContentType != tc.contentType || p.KeyCheck.Forbidden != tc.forbidden {
			t.Errorf("%s: ContentType = %q, Forbidden = %+v, want %q and %+v", tc.id, p.KeyCheck.ContentType, p.KeyCheck.Forbidden, tc.contentType, tc.forbidden)
		}
	}
	// Synthetic values using the providers' documented response shapes.
	successes := map[string][]string{
		"aiark":         {`{"total":0}`},
		"airscale":      {`{"response":{"credits":0}}`, `{"credits":"0"}`},
		"hunter":        {`{"data":{"requests":{"searches":{"remaining":0}}}}`},
		"keenable":      {`{"account":{"balance":{"amount":0}}}`},
		"numlookupapi":  {`{"account_id":1}`},
		"scrapegraphai": {`{"remaining":0}`},
		"search1api":    {`{"usage":0}`},
		"serpapi":       {`{"account_id":"test-account"}`},
	}
	for id, p := range c.providers {
		if p.KeyCheck == nil {
			continue
		}
		t.Run(id, func(t *testing.T) {
			if !p.OwnKeyAllowed() {
				t.Error("key check on a provider customers can't connect")
			}
			if len(successes[id]) == 0 {
				t.Fatal("missing a documented success fixture")
			}
			for _, body := range successes[id] {
				if got := p.KeyCheck.Result(200, []byte(body)); got != KeyValid {
					t.Errorf("HTTP 200 %s: got %s, want %s", body, got, KeyValid)
				}
				if got := p.KeyCheck.Result(202, []byte(body)); got != KeyUnknown {
					t.Errorf("HTTP 202 %s: got %s, want %s", body, got, KeyUnknown)
				}
			}
			for _, body := range []string{``, `{}`, `{"account":null}`, `<html>Request error</html>`} {
				if got := p.KeyCheck.Result(200, []byte(body)); got != KeyUnknown {
					t.Errorf("HTTP 200 %q: got %s, want %s", body, got, KeyUnknown)
				}
			}
		})
	}
}
