package catalog

import (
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
    category: data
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
		{"unknown", "eu"},
		{"unknown", "other"},
		{"unknown", "us\ndata_region_source: http://example.org"},
		{"id: find", "id: A"},
		{"id: find", "id: a--b"},
		{"name: Find", "name: ''"},
		{"description: Find items", "description: ''"},
		{"category: data", "category: other"},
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
