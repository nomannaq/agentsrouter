package catalog

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

func siteTool(params ...Param) Tool { return Tool{Exit: true, Params: params} }

func text(name string, kind AddressKind) Param {
	return Param{Name: name, Type: ParamString, MaxLength: new(4000), Address: kind}
}

func sitesOf(t *testing.T, tool Tool, args map[string]any) ([]string, error) {
	t.Helper()
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	return tool.Sites(parse(t, tool, string(raw)))
}

func TestSiteOfAnAddress(t *testing.T) {
	for _, tc := range []struct {
		kind     AddressKind
		in, want string // An empty want is refused.
	}{
		{AddressPage, "https://example.com", "example.com"},
		{AddressPage, "HTTP://Docs.Example.COM:8443/a?b=c@d.com#e", "docs.example.com"},
		{AddressPage, "https://example.com./", "example.com"},
		{AddressPage, "https://example.com.evil.com/", "example.com.evil.com"},
		{AddressPage, "https://xn--bcher-kva.example/", "xn--bcher-kva.example"},
		{AddressPage, "https://example.com?q=a%20b", "example.com"},
		{AddressPage, "https://example.com/\\evil.com", "example.com"},
		{AddressPage, "https://example.com/redirect?to=https://evil.com", "example.com"},

		{AddressPage, "https://example.com@evil.com/", ""},
		{AddressPage, "https://evil.com\\@example.com/", ""},
		{AddressPage, "https://example.com\\@evil.com/", ""},
		{AddressPage, "https://example.com#@evil.com/", ""},
		{AddressPage, "https://example.com?@evil.com/", ""},
		{AddressPage, "https://example.com%2eevil.com/", ""},
		{AddressPage, "https://example.com%c3%9f.evil.com/", ""},
		{AddressPage, "https://example.com\uff0fevil.com/", ""},
		// Programs disagree about these letters.
		{AddressPage, "https://b\u00fccher.example/", ""},
		{AddressPage, "https://stra\u00dfe.de/", ""},
		{AddressPage, "https://exa\u115fmple.com/", ""},
		{AddressPage, "https://\uff45xample.com/", ""},
		{AddressEmail, "ann@stra\u00dfe.de", ""},
		{AddressDomain, "stra\u00dfe.de", ""},
		{AddressPage, "https://exam\nple.com/", ""},
		{AddressPage, "https://exam ple.com/", ""},
		{AddressPage, " https://example.com/", ""},
		{AddressPage, "https:/example.com/", ""},
		{AddressPage, "https:example.com", ""},
		{AddressPage, "https:///example.com/", ""},
		{AddressPage, "//example.com/", ""},
		{AddressPage, "example.com", ""},
		{AddressPage, "ftp://example.com/", ""},
		{AddressPage, "file:///etc/passwd", ""},
		{AddressPage, "javascript:alert(1)//example.com", ""},
		{AddressPage, "https://example.com:x/", ""},
		{AddressPage, "https://example..com/", ""},
		{AddressPage, "https://example.com../", ""},
		{AddressPage, "https://127.0.0.1/", ""},
		{AddressPage, "https://2130706433/", ""},
		{AddressPage, "https://0x7f.0.0.0x1/", ""},
		{AddressPage, "https://[::1]/", ""},
		{AddressPage, "https://localhost/", ""},
		{AddressPage, "https://" + strings.Repeat("a.", 200) + "com/", ""},

		{AddressEmail, "ann.lee+news@Example.com", "example.com"},
		{AddressEmail, "ann@example.com@evil.com", ""},
		{AddressEmail, "ann%evil.com@example.com", ""},
		{AddressEmail, "evil.com!ann@example.com", ""},
		{AddressEmail, "\"a@evil.com\"@example.com", ""},
		{AddressEmail, "ann@evil.com,bob@example.com", ""},
		{AddressEmail, "Ann <ann@example.com>", ""},
		{AddressEmail, "ann@[10.0.0.1]", ""},
		{AddressEmail, "@example.com", ""},
		{AddressEmail, "example.com", ""},

		{AddressDomain, "Example.com", "example.com"},
		{AddressDomain, "https://example.com", ""},
		{AddressDomain, "example.com/evil.com", ""},
		{AddressDomain, "example.com:80", ""},
		{AddressDomain, "example.com evil.com", ""},
		{AddressDomain, "Acme", ""},
		{"unknown", "example.com", ""},
	} {
		sites, err := sitesOf(t, siteTool(text("in", tc.kind)), map[string]any{"in": tc.in})
		if tc.want == "" {
			if refused, ok := errors.AsType[*SiteError](err); !ok || refused.Input != "in" || refused.Site != "" {
				t.Errorf("%s %q: %v, error %v, want it refused", tc.kind, tc.in, sites, err)
			}
			continue
		}
		if err != nil || !slices.Equal(sites, []string{tc.want}) {
			t.Errorf("%s %q: %v, error %v, want %s", tc.kind, tc.in, sites, err, tc.want)
		}
	}
}

func TestSitesOfACall(t *testing.T) {
	page := text("url", AddressPage)
	list := Param{Name: "urls", Type: ParamArray, MaxItems: new(5), Items: &Param{Type: ParamString, MaxLength: new(100), Address: AddressPage}}
	nested := Param{Name: "to", Type: ParamObject, Properties: []Param{text("mail", AddressEmail)}}
	format := Param{Name: "format", Type: ParamString, Enum: []string{"google.com", "text"}}
	tool := siteTool(page, list, nested, format, text("company", ""))

	for name, tc := range map[string]struct {
		args  map[string]any
		want  []string
		input string // the input of the error
		fails bool
	}{
		"all of them":      {args: map[string]any{"url": "https://a.com", "urls": []string{"https://b.com", "https://c.com"}, "to": map[string]any{"mail": "x@d.com"}}, want: []string{"a.com", "b.com", "c.com", "d.com"}},
		"one is unclear":   {args: map[string]any{"urls": []string{"https://b.com", "c.com"}}, input: "urls", fails: true},
		"none":             {args: map[string]any{}, fails: true},
		"an empty one":     {args: map[string]any{"url": ""}, fails: true},
		"an empty list":    {args: map[string]any{"urls": []string{}}, fails: true},
		"only a name":      {args: map[string]any{"company": "Acme"}, fails: true},
		"only a guess":     {args: map[string]any{"company": "acme.com"}, fails: true},
		"a name":           {args: map[string]any{"url": "https://a.com", "company": "J.Smith"}, want: []string{"a.com"}},
		"a sentence":       {args: map[string]any{"url": "https://a.com", "company": "the links to b.com"}, want: []string{"a.com"}},
		"a fixed choice":   {args: map[string]any{"url": "https://a.com", "format": "google.com"}, want: []string{"a.com"}},
		"a domain":         {args: map[string]any{"url": "https://a.com", "company": " B.com "}, want: []string{"a.com", "b.com"}},
		"an address":       {args: map[string]any{"url": "https://a.com", "company": " https://b.com:80/c d"}, want: []string{"a.com", "b.com"}},
		"an unclear one":   {args: map[string]any{"url": "https://a.com", "company": `https://a.com\@b.com/c`}, input: "company", fails: true},
		"an IP address":    {args: map[string]any{"url": "https://a.com", "company": "http://203.0.113.7/"}, input: "company", fails: true},
		"no slashes":       {args: map[string]any{"url": "https://a.com", "company": "https:b.com"}, input: "company", fails: true},
		"a broken address": {args: map[string]any{"url": "https://a.com", "company": `https:/\b.com\c`}, input: "company", fails: true},
		"no scheme":        {args: map[string]any{"url": "https://a.com", "company": "//b.com/a b"}, input: "company", fails: true},
		"a hidden tab":     {args: map[string]any{"url": "https://a.com", "company": "ht\ttps://b.com/"}, want: []string{"a.com", "b.com"}},
		"a hidden letter":  {args: map[string]any{"url": "https://a.com", "company": "\u200bhttps://b.com/"}, want: []string{"a.com", "b.com"}},
		"a control one":    {args: map[string]any{"url": "https://a.com", "company": "\u0001b.com"}, want: []string{"a.com", "b.com"}},
		"several lines":    {args: map[string]any{"url": "https://a.com", "company": "the title\nand the price"}, want: []string{"a.com"}},
		"another scheme":   {args: map[string]any{"url": "https://a.com", "company": "ftp://b.com"}, input: "company", fails: true},
		"an email":         {args: map[string]any{"url": "https://a.com", "company": "x@b.github.io"}, want: []string{"a.com", "b.github.io"}},
	} {
		sites, err := sitesOf(t, tool, tc.args)
		refused, ok := errors.AsType[*SiteError](err)
		if ok != tc.fails || ok && refused.Input != tc.input || !ok && (err != nil || !slices.Equal(sites, tc.want)) {
			t.Errorf("%s: %v, error %#v", name, sites, err)
		}
	}
}

// Every address in an example must be readable, or an agent that follows it
// would be refused. An example may do without one, such as with a phone number.
func TestExamplesNameTheirSites(t *testing.T) {
	for _, match := range embedded(t).Search(Filter{}) {
		if !match.Tool.Exit {
			continue
		}
		args, err := match.Tool.exampleArgs()
		if err != nil {
			t.Fatal(err)
		}
		_, err = match.Tool.Sites(args)
		if refused, ok := errors.AsType[*SiteError](err); err != nil && (!ok || refused.Input != "") {
			t.Errorf("%s/%s: %#v", match.Provider.ID, match.Tool.ID, err)
		}
	}
}

func TestAddressValidation(t *testing.T) {
	for content, ok := range map[string]bool{
		"{name: q, type: string, address: page, required: true, max_length: 2, description: Query}": true,
		"{name: q, type: string, address: site, required: true, max_length: 2, description: Query}": false,
	} {
		data := strings.Replace(valid, "{name: q, type: string, required: true, max_length: 2, description: Query}", content, 1)
		if _, err := load(fixture(strings.Replace(data, "    guard: skip", "    guard: skip\n    exit: true", 1))); (err == nil) != ok {
			t.Errorf("%s: %v", content, err)
		}
		if _, err := load(fixture(data)); err == nil {
			t.Errorf("accepted an address in a tool without exit: %s", content)
		}
	}
	data := strings.Replace(valid, "guard: skip", "guard: skip\n    exit: true", 1)
	if _, err := load(fixture(strings.Replace(data, "{name: n, type: integer,", "{name: n, type: integer, address: page,", 1))); err == nil {
		t.Error("accepted a number as an address")
	}
}

func TestCovers(t *testing.T) {
	for _, tc := range []struct {
		listed, site string
		want         bool
	}{
		{"example.com", "example.com", true},
		{"example.com", "a.docs.example.com", true},
		{"example.com", "notexample.com", false},
		{"docs.example.com", "example.com", false},
		{"example.co.uk", "docs.example.co.uk", true},
		{"ann.github.io", "docs.ann.github.io", true},
		// Anyone can get these names, though not the listed one.
		{"amazonaws.com", "evil.s3.amazonaws.com", false},
		{"amazonaws.com", "s3.amazonaws.com", false},
		{"run.app", "evil.a.run.app", false},
		{"amazonaws.com", "docs.amazonaws.com", true},
		{"ann.s3.amazonaws.com", "ann.s3.amazonaws.com", true},
		// As when a later version of the list of shared names has a new one.
		{"github.io", "evil.github.io", false},
	} {
		if Covers(tc.listed, tc.site) != tc.want {
			t.Errorf("%s covers %s: want %v", tc.listed, tc.site, tc.want)
		}
	}
}

func TestSharedSite(t *testing.T) {
	for site, want := range map[string]bool{
		"co.uk": true, "github.io": true, "com": true, "example.com": false, "ann.github.io": false, "example.co.uk": false,
	} {
		if SharedSite(site) != want {
			t.Errorf("%s: want %v", site, want)
		}
	}
}
