package catalog

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

const valid = `id: demo
name: Demo
homepage: https://example.org
base_url: https://example.org/v1
auth: {type: bearer}
data_region: unknown
tools:
  - id: find
    name: Find
    description: Find items
    category: companies
    method: GET
    path: /find
    timeout: 1s
    guard: skip
    params:
      - {name: q, type: string, required: true, max_length: 2, description: Query}
      - {name: mode, type: string, enum: [a, b], default: a, description: Mode}
      - {name: n, type: integer, min: 1, max: 10, default: 2, description: Count}
      - {name: flag, type: boolean, default: false, description: Flag}
    example: {q: ok}
    pricing:
      source: https://example.org
      verified_at: 2020-01-01
      currency: USD
      cost: &lines
        - {name: item, amount_micro: 2, when: {param: mode, in: [a, b]}, units: {param: n, response: data.items, free: 0, per: 1}}
      price: *lines
`

func fixture(data string) fstest.MapFS {
	return fstest.MapFS{"demo.yaml": {Data: []byte(data)}}
}

func TestFixedRequestValidation(t *testing.T) {
	withTool := func(content string) string {
		return strings.Replace(valid, "    params:", "    "+content+"\n    params:", 1)
	}
	for _, name := range []string{
		"Authorization", "Proxy-Authorization", "Host", "Cookie", "Content-Length", "Content-Type",
		"Content-Encoding", "Transfer-Encoding", "Connection", "Keep-Alive", "TE", "Trailer", "Upgrade",
		"Proxy-Custom", "x-ar-any", "bad name",
	} {
		if _, err := load(fixture(withTool("headers: {'" + name + "': example}"))); err == nil {
			t.Errorf("accepted header %q", name)
		}
	}
	for _, content := range []string{
		"headers: {X-Example: a, x-example: b}",
		"headers: {X-Example: ''}",
		`headers: {X-Example: "a\r\nb"}`,
		"headers: {X-Example: 'café'}",
		"headers: {X-Example: true}",
		"headers: {X-Example: " + strings.Repeat("x", 1025) + "}",
		"fixed: {q: example}",
		"fixed: {n: 2}",
		"fixed: {async: [false]}",
		"fixed: {async: {enabled: false}}",
		"fixed: {async: null}",
		"fixed: {async: 1.5}",
	} {
		if _, err := load(fixture(withTool(content))); err == nil {
			t.Errorf("accepted invalid fixed request: %.100s", content)
		}
	}
	for _, tc := range []struct{ auth, content string }{
		{"type: header, name: X-Example", "headers: {x-example: value}"},
		{"type: query, name: token", "fixed: {token: value}"},
	} {
		data := strings.Replace(withTool(tc.content), "type: bearer", tc.auth, 1)
		if _, err := load(fixture(data)); err == nil {
			t.Errorf("accepted credential collision for %s", tc.auth)
		}
	}
	for _, field := range []string{"mode", "n"} {
		data := strings.Replace(withTool("fixed: {custom: a}"), "param: "+field+",", "param: custom,", 1)
		if _, err := load(fixture(data)); err == nil {
			t.Errorf("accepted pricing against fixed parameter in place of %s", field)
		}
	}
	placeholder := strings.Replace(withTool("fixed: {q: example}"), "path: /find", "path: /find/{q}", 1)
	if _, err := load(fixture(placeholder)); err == nil {
		t.Error("accepted a fixed parameter for a path placeholder")
	}
	c, err := load(fixture(withTool("headers: {X-Example: value}\n    fixed: {async: false, count: 3, format: json}")))
	if err != nil {
		t.Fatal(err)
	}
	provider, tool, _ := c.Tool("demo", "find")
	public, err := json.Marshal(provider)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(public), "X-Example") || strings.Contains(string(public), `"async"`) {
		t.Fatal("public catalog exposed fixed values")
	}
	if tool.Fixed["count"] != int64(3) {
		t.Fatal("fixed integer was not normalized")
	}
	tool.Headers["X-Example"] = "modified"
	tool.Fixed["count"] = int64(9)
	_, again, _ := c.Tool("demo", "find")
	if again.Headers["X-Example"] != "value" || again.Fixed["count"] != int64(3) {
		t.Fatal("fixed catalog values were mutable through a returned tool")
	}
}

func TestBasicAuthValidation(t *testing.T) {
	for _, tc := range []struct {
		auth, hint string
		valid      bool
	}{
		{"type: basic, secret: pair", "\nkey_hint: Enter username and password", true},
		{"type: basic, secret: username", "", true},
		{"type: basic, secret: password", "", true},
		{"type: basic, secret: pair", "", false},
		{"type: basic", "", false},
		{"type: basic, secret: unsupported", "", false},
		{"type: basic, secret: username, name: Authorization", "", false},
		{"type: basic, secret: username, name: ''", "", false},
		{"type: bearer, secret: username", "", false},
		{"type: bearer, secret: ''", "", false},
	} {
		t.Run(tc.auth+tc.hint, func(t *testing.T) {
			data := strings.Replace(valid, "auth: {type: bearer}", "auth: {"+tc.auth+"}"+tc.hint, 1)
			if _, err := load(fixture(data)); (err == nil) != tc.valid {
				t.Fatalf("valid = %t, error = %v", tc.valid, err)
			}
		})
	}
}

func TestAccountAuthValidation(t *testing.T) {
	account := strings.Replace(valid, "auth: {type: bearer}", "auth: {type: account}\naccess: Reads things", 1)
	c, err := load(fixture(account))
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := c.Provider("demo"); !p.UsesAccount() || p.Auth.ValidKey([]byte("pasted")) {
		t.Error("an account provider takes a pasted key")
	}
	if _, ok := c.Without("demo").Provider("demo"); ok {
		t.Error("Without kept the provider")
	}
	for _, data := range []string{
		strings.Replace(account, "\naccess: Reads things", "", 1),
		strings.Replace(account, "access:", "key_hint: Paste it\naccess:", 1),
		strings.Replace(account, "type: account", "type: account, name: X-Key", 1),
		strings.Replace(valid, "auth: {type: bearer}", "auth: {type: bearer}\naccess: Reads things", 1),
	} {
		if _, err := load(fixture(data)); err == nil {
			t.Errorf("accepted:\n%s", data[:160])
		}
	}
}

func TestFreeToolValidation(t *testing.T) {
	head, _, _ := strings.Cut(valid, "      cost: &lines")
	if _, err := load(fixture(head)); err == nil {
		t.Error("accepted a tool with no price that isn't marked free")
	}
	c, err := load(fixture(head + "      free: true\n"))
	if err != nil {
		t.Fatal(err)
	}
	_, tool, _ := c.Tool("demo", "find")
	if charge, err := tool.ExampleCharge(); err != nil || charge != 0 || !tool.Pricing.Fixed() {
		t.Errorf("a free call costs %d, %v", charge, err)
	}
	if _, err := load(fixture(valid + "      free: true\n")); err == nil {
		t.Error("accepted a free tool with a price")
	}
}

func TestValidation(t *testing.T) {
	if _, err := load(fixture(valid)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ from, to string }{
		{"id: demo", "id: other"},
		{"name: Demo", "name: ''"},
		{"homepage: https://example.org", "homepage: ''"},
		{"type: bearer", "type: bearer, name: key"},
		{"type: bearer", "type: query"},
		{"type: bearer", "type: header"},
		{"type: bearer", "type: other"},
		{"type: bearer", "type: header, name: 'X Key'"},
		{"type: bearer", "type: header, name: Host"},
		{"type: bearer", "type: header, name: content-length"},
		{"type: bearer", "type: header, name: X-AR-Key"},
		{"type: bearer", "type: query, name: 'a&b'"},
		{"type: bearer", "type: query, name: q"},
		{"unknown", "eu"},
		{"unknown", "other"},
		{"unknown", "us\ndata_region_source: http://example.org"},
		{"id: find", "id: A"},
		{"id: find", "id: a--b"},
		{"name: Find", "name: ''"},
		{"description: Find items", "description: ''"},
		{"category: companies", "category: data"},
		{"GET", "PUT"},
		{"1s", "0s"},
		{"1s", "121s"},
		{"skip", "other"},
		{"description: Query", "description: ''"},
		{"name: q", "name: ''"},
		{"name: flag", "name: n"},
		{"type: boolean", "type: other"},
		{", max_length: 2", ""},
		{"max_length: 2", "max_length: 0"},
		{"max_length: 2", "min: 1, max_length: 2"},
		{"type: integer", "type: integer, max_length: 1"},
		{"type: integer", "type: integer, enum: [a]"},
		{"enum: [a, b]", "enum: []"},
		{"enum: [a, b]", "enum: [a, a]"},
		{"min: 1, ", ""},
		{"max: 10, ", ""},
		{"min: 1", "min: 11"},
		{"default: 2", "default: 11"},
		{"default: a", "default: c"},
		{"default: false", "default: 'false'"},
		{"required: true", "required: true, default: x"},
		{"q: ok", "q: long"},
		{"q: ok", "other: ok"},
		{"source: https", "source: http"},
		{"2020-01-01", "2021-02-29"},
		{"2020-01-01", "9999-12-31"},
		{"currency: USD", "currency: GBP"},
		{"\n      currency: USD", ""},
		{"type: boolean", "type: array"},
		{"type: boolean", "type: object"},
		{"type: boolean", "type: boolean, max_items: 1"},
		{"type: boolean", "type: boolean, properties: [{name: a, type: boolean, description: A}]"},
		{"type: boolean, default: false", "type: array, max_items: 1, items: {type: string}"},
		{"type: boolean, default: false", "type: array, max_items: 0, items: {type: string, max_length: 1}"},
		{"type: boolean, default: false", "type: array, max_items: 1, items: {name: x, type: string, max_length: 1}"},
		{"type: boolean, default: false", "type: array, max_items: 1, items: {type: string, max_length: 1}, default: [ab]"},
		{"type: boolean, default: false", "type: object, properties: []"},
		{"type: boolean, default: false", "type: object, properties: [{name: a, type: string, description: A}]"},
		{"type: boolean, default: false", "type: object, properties: [{name: a, type: boolean, description: A}], default: {b: true}"},
		{"price: *lines", "price: []"},

		{"price: *lines", "price: [{name: x, amount_micro: 1}, {name: x, amount_micro: 2}]"},
		{"price: *lines", "price: *lines\n      typo: true"},
		{"name: item", "name: ''"},
		{"amount_micro: 2", "amount_micro: 0"},
		{"amount_micro: 2", "amount_micro: 1000000001"},
		{"param: mode", "param: q"},
		{"param: mode", "param: missing"},
		{", default: a", ""},
		{"in: [a, b]", "in: []"},
		{"in: [a, b]", "in: [a, a]"},
		{"in: [a, b]", "in: [a, b, c]"},
		{"in: [a, b]", "in: [a]"},
		{"param: n", "param: mode"},
		{"param: n", "param: missing"},
		{", default: 2", ""},
		{"data.items", "$.items"},
		{"data.items", "data..items"},
		{"free: 0", "free: -1"},
		{"free: 0", "free: 1"},
		{"per: 1", "per: 0"},
		{"max: 10", "max: 9223372036854775807"},
		{"price: *lines", "price: *lines\n---\n{}"},
	} {
		t.Run(tc.from+"->"+tc.to, func(t *testing.T) {
			data := strings.Replace(valid, tc.from, tc.to, 1)
			if data == valid {
				t.Fatal("mutation missed")
			}
			if _, err := load(fixture(data)); err == nil || !strings.Contains(err.Error(), "demo.yaml") {
				t.Fatalf("expected file error, got %v", err)
			}
		})
	}
	for _, base := range []string{"http://example.org", "https:///v1", "https://user@example.org", "https://example.org/", "https://example.org?q", "https://example.org#x"} {
		if _, err := load(fixture(strings.Replace(valid, "https://example.org/v1", base, 1))); err == nil {
			t.Errorf("accepted base %s", base)
		}
	}
	for _, path := range []string{"find", "//find", "/a//b", "/..", "/a?", "/a#", "/a\\b", "/%20", "/{id}", "/{q}x", "/{mode}", "/{n}", "/{q"} {
		if _, err := load(fixture(strings.Replace(valid, "/find", "'"+path+"'", 1))); err == nil {
			t.Errorf("accepted path %s", path)
		}
	}
}

func TestApprovalValidation(t *testing.T) {
	for _, tc := range []struct {
		block string
		want  string
	}{
		{"{byok: other, reviewed_at: 2020-01-01}", "unknown approval.byok"},
		{"{resale: other, reviewed_at: 2020-01-01}", "unknown approval.resale"},
		{"{byok: allowed, reviewed_at: 2020-01-01}", "approval.byok_evidence required"},
		{"{byok: denied, byok_evidence: ' ', reviewed_at: 2020-01-01}", "approval.byok_evidence required"},
		{"{resale: terms, resale_evidence: http://example.org, reviewed_at: 2020-01-01}", "https approval.resale_evidence required"},
		{"{resale: terms, resale_evidence: terms, reviewed_at: 2020-01-01}", "https approval.resale_evidence required"},
		{"{resale: agreement, resale_evidence: https://example.org, reviewed_at: 2020-01-01}", "internal approval.resale_evidence required"},
		{"{resale: agreement, reviewed_at: 2020-01-01}", "internal approval.resale_evidence required"},
		{"{byok: allowed, byok_evidence: https://example.org}", "invalid approval.reviewed_at"},
		{"{byok: allowed, byok_evidence: https://example.org, reviewed_at: 2020-02-30}", "invalid approval.reviewed_at"},
		{"{byok: allowed, byok_evidence: https://example.org, reviewed_at: 9999-12-31}", "invalid approval.reviewed_at"},
		{"{byok_evidence: https://example.org}", "approval.byok_evidence requires a byok decision"},
		{"{resale_evidence: contract-123}", "approval.resale_evidence requires a resale decision"},
		{"{reviewed_at: 2020-01-01}", "approval.reviewed_at requires a decision"},
		{"{resale: terms, resale_evidence: https://example.org, byok_evidence: x, reviewed_at: 2020-01-01}", "approval.byok_evidence requires a byok decision"},
		{"{byok: allowed, byok_evidence: x, resale_evidence: y, reviewed_at: 2020-01-01}", "approval.resale_evidence requires a resale decision"},
	} {
		t.Run(tc.block, func(t *testing.T) {
			_, err := load(fixture(valid + "approval: " + tc.block + "\n"))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestLoadApproval(t *testing.T) {
	const (
		evidence = "https://example.org/terms#4"
		reviewed = "2020-01-01"
	)
	for _, tc := range []struct {
		name, block string
		want        Approval
	}{
		{
			name: "defaults",
			want: Approval{BYOK: BYOKUnknown, Resale: ResaleNone},
		},
		{
			name:  "allowed and terms",
			block: "{byok: allowed, byok_evidence: " + evidence + ", resale: terms, resale_evidence: " + evidence + ", reviewed_at: " + reviewed + "}",
			want:  Approval{BYOK: BYOKAllowed, BYOKEvidence: evidence, Resale: ResaleTerms, ResaleEvidence: evidence, ReviewedAt: reviewed},
		},
		{
			name:  "denied",
			block: "{byok: denied, byok_evidence: " + evidence + ", reviewed_at: " + reviewed + "}",
			want:  Approval{BYOK: BYOKDenied, BYOKEvidence: evidence, Resale: ResaleNone, ReviewedAt: reviewed},
		},
		{
			name:  "agreement",
			block: "{resale: agreement, resale_evidence: contract-123, reviewed_at: " + reviewed + "}",
			want:  Approval{BYOK: BYOKUnknown, Resale: ResaleAgreement, ResaleEvidence: "contract-123", ReviewedAt: reviewed},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := valid
			if tc.block != "" {
				data += "approval: " + tc.block + "\n"
			}
			c, err := load(fixture(data))
			if err != nil {
				t.Fatal(err)
			}
			p, _, ok := c.Tool("demo", "find")
			if !ok {
				t.Fatal("missing demo tool")
			}
			if p.Approval != tc.want {
				t.Errorf("approval = %+v, want %+v", p.Approval, tc.want)
			}
			if tc.block == "" && (p.OwnKeyAllowed() || p.OurKeyAllowed()) {
				t.Error("provider without approval allows a key")
			}
		})
	}
}

func TestLoadErrors(t *testing.T) {
	if _, err := load(fstest.MapFS{}); err == nil {
		t.Fatal("accepted empty catalog")
	}
	_, tools, _ := strings.Cut(valid, "tools:\n")
	files := fixture(valid + tools)
	files["other.yaml"] = &fstest.MapFile{Data: []byte(strings.Replace(valid, "price: *lines", "price: *lines\n      cost_extra: []", 1))}
	files["duplicate.yaml"] = &fstest.MapFile{Data: []byte(valid)}
	_, err := load(files)
	for _, want := range []string{"demo.yaml tool find", "duplicate tool", "other.yaml", "duplicate provider"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("missing %s in %v", want, err)
		}
	}
}

func TestPricingCoverage(t *testing.T) {
	prefix, _, _ := strings.Cut(valid, "      cost:")
	prefix = strings.Replace(prefix, "type: boolean, default: false", "type: string, enum: [x, y], default: x", 1)
	const gap = `
        - {name: first, amount_micro: 1, when: {param: mode, in: [a]}}
        - {name: second, amount_micro: 1, when: {param: flag, in: [x]}}
`
	const flat = " [{name: base, amount_micro: 1}]\n"
	for _, tc := range []struct{ cost, price, want string }{
		{" []\n", flat, "cost required"},
		{gap, flat, "cost: zero"},
		{flat, gap, "price: zero"},
	} {
		_, err := load(fixture(prefix + "      cost:" + tc.cost + "      price:" + tc.price))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("want %s, got %v", tc.want, err)
		}
	}
}

func TestVerifiedAtSlack(t *testing.T) {
	p, err := readProvider(fixture(valid), "demo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	normalize(&p)
	now := time.Date(2026, time.December, 15, 22, 5, 0, 0, time.UTC)
	p.Tools[0].Pricing.VerifiedAt = "2026-12-16"
	if errs := validate("demo.yaml", p, now); len(errs) != 0 {
		t.Fatalf("next day rejected: %v", errs)
	}
	p.Tools[0].Pricing.VerifiedAt = "2026-12-17"
	if errs := validate("demo.yaml", p, now); len(errs) != 1 || !strings.Contains(errs[0].Error(), "verified_at") {
		t.Fatalf("expected verified_at error two days ahead, got %v", errs)
	}
}
