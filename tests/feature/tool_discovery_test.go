package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.yaml.in/yaml/v4"

	"app/internal/accounts"
	"app/internal/catalog"
	"app/services"
	"app/tests"
)

type listedTool struct {
	Provider   string  `json:"provider"`
	Tool       string  `json:"tool"`
	Category   string  `json:"category"`
	DataRegion string  `json:"data_region"`
	Connected  bool    `json:"connected"`
	ConnectURL *string `json:"connect_url"`
}

func (l listedTool) id() string { return l.Provider + "/" + l.Tool }

func (f toolFixture) list(t *testing.T, query string) []listedTool {
	t.Helper()
	var body struct {
		Tools []listedTool `json:"tools"`
	}
	res := f.client.WithToken(f.token).GetJSON("/v1/tools" + query).AssertOK()
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatal(err)
	}
	if body.Tools == nil {
		t.Errorf("%s: tools is null, want a list", query)
	}
	return body.Tools
}

func TestToolsAreListed(t *testing.T) {
	f := newToolFixture(t) // It has a key for Exa only.
	all := f.list(t, "")
	callable := services.From(f.client.Context()).Catalog.Search(catalog.Filter{})
	if len(all) != len(callable) {
		t.Errorf("%d tools, want the %d callable ones", len(all), len(callable))
	}
	for _, tool := range all {
		if tool.Connected != (tool.Provider == "exa") {
			t.Errorf("%s: connected = %v", tool.id(), tool.Connected)
		}
		switch {
		case tool.Connected && tool.ConnectURL != nil:
			t.Errorf("%s is connected but has a connect_url", tool.id())
		case !tool.Connected && (tool.ConnectURL == nil || *tool.ConnectURL != fmt.Sprintf("http://localhost/tools/%s?workspace=%d", tool.id(), f.orgID)):
			t.Errorf("%s: connect_url = %v", tool.id(), tool.ConnectURL)
		}
	}

	if first := f.list(t, "?q=google+maps")[0]; first.Category != "location" {
		t.Errorf("the best match for google maps is %s", first.id())
	}
	for query, matches := range map[string]func(listedTool) bool{
		"?category=people":                func(l listedTool) bool { return l.Category == "people" },
		"?data_region=eu":                 func(l listedTool) bool { return l.DataRegion == "eu" },
		"?data_region=eu&category=people": func(l listedTool) bool { return l.DataRegion == "eu" && l.Category == "people" },
		"?provider=serpapi":               func(l listedTool) bool { return l.Provider == "serpapi" },
		"?connected=true":                 func(l listedTool) bool { return l.Connected },
		"?connected=false":                func(l listedTool) bool { return !l.Connected },
		"?category=search&connected=true": func(l listedTool) bool { return l.Category == "search" && l.Connected },
	} {
		want := slices.DeleteFunc(slices.Clone(all), func(l listedTool) bool { return !matches(l) })
		got := f.list(t, query)
		if len(want) == 0 || len(got) != len(want) {
			t.Errorf("%s: %d tools, want %d", query, len(got), len(want))
		}
		for _, tool := range got {
			if !matches(tool) {
				t.Errorf("%s returned %s", query, tool.id())
			}
		}
	}
	for _, query := range []string{"?q=xylophone", "?provider=nobody", "?provider=decodo", "?category=screenshots"} {
		if got := f.list(t, query); len(got) != 0 {
			t.Errorf("%s: %d tools, want none", query, len(got))
		}
	}
}

func TestUnknownToolFiltersAreRefused(t *testing.T) {
	f := newToolFixture(t)
	const unknownCategory = "Unknown category. Use search, scraping, screenshots, people, email-verification, phone, " +
		"companies, ecommerce, social, finance, location or code."
	for query, message := range map[string]string{
		"?categorie=people":              "Unknown filter. Use q, category, data_region, provider or connected.",
		"?category=persons":              unknownCategory,
		"?category=":                     unknownCategory,
		"?data_region=EU":                "Unknown data_region. Use eu, us, global or unknown.",
		"?connected=yes":                 "connected must be true or false.",
		"?q=a&q=b":                       "Give each filter once.",
		"?q=%zz":                         "The query string is malformed.",
		"?q=%ff":                         "q must be valid UTF-8 of at most 200 characters.",
		"?q=" + strings.Repeat("a", 201): "q must be valid UTF-8 of at most 200 characters.",
	} {
		f.client.WithToken(f.token).GetJSON("/v1/tools" + query).AssertStatus(http.StatusUnprocessableEntity).
			AssertExactJSON(map[string]any{"error": map[string]string{"code": "invalid_query", "message": message}})
	}
}

// Agents read the allowed values from the contract.
func TestTheContractListsEveryFilterValue(t *testing.T) {
	raw, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Components struct {
			Schemas struct {
				Category   struct{ Enum []catalog.Category } `yaml:"Category"`
				DataRegion struct{ Enum []catalog.Region }   `yaml:"DataRegion"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if got := doc.Components.Schemas.Category.Enum; !slices.Equal(got, catalog.Categories()) {
		t.Errorf("categories = %v, want %v", got, catalog.Categories())
	}
	if got := doc.Components.Schemas.DataRegion.Enum; !slices.Equal(got, catalog.Regions()) {
		t.Errorf("regions = %v, want %v", got, catalog.Regions())
	}
}

func TestToolIsDescribed(t *testing.T) {
	f := newToolFixture(t)
	res := f.client.WithToken(f.token).GetJSON("/v1/tools/exa/search").AssertOK()
	res.AssertJSON(map[string]any{
		"provider": "exa", "provider_name": "Exa", "tool": "search", "name": "Web search", "category": "search",
		"data_region": "unknown", "connected": true, "timeout_seconds": 30,
		"price":   map[string]any{"currency": "USD", "fixed": false, "example_max_micro": 7000},
		"example": map[string]any{"query": "latest EU AI Act guidance", "numResults": 5},
		"input_schema": map[string]any{
			"type": "object", "additionalProperties": false, "required": []string{"query"},
			"properties": map[string]any{"numResults": map[string]any{"type": "integer", "minimum": 1, "maximum": 25, "default": 10}},
		},
	})

	for _, path := range []string{"/v1/tools/exa/nothing", "/v1/tools/nobody/search", "/v1/tools/decodo/scrape"} {
		f.client.WithToken(f.token).GetJSON(path).AssertStatus(http.StatusNotFound).
			AssertExactJSON(map[string]any{"error": map[string]string{"code": "tool_not_found", "message": "No such tool."}})
	}
	for _, path := range []string{"/v1/tools", "/v1/tools/exa/search"} {
		f.client.GetJSON(path).AssertUnauthorized()
	}
}

// A new field on a catalog type must not reach customers by accident.
func TestToolResponsesHoldNoInternalFields(t *testing.T) {
	f := newToolFixture(t)
	allowed := documentedFields(t)
	bodies := []string{f.client.WithToken(f.token).GetJSON("/v1/tools").AssertOK().Body}
	for _, m := range services.From(f.client.Context()).Catalog.Search(catalog.Filter{}) {
		body := f.client.WithToken(f.token).GetJSON("/v1/tools/" + m.Provider.ID + "/" + m.Tool.ID).AssertOK().Body
		if strings.Contains(body, m.Provider.BaseURL) || strings.Contains(body, m.Provider.Approval.BYOKEvidence) {
			t.Errorf("%s/%s shows the provider's address or our approval notes", m.Provider.ID, m.Tool.ID)
		}
		bodies = append(bodies, body)
	}
	for _, body := range bodies {
		var value any
		if err := json.Unmarshal([]byte(body), &value); err != nil {
			t.Fatal(err)
		}
		checkFields(t, value, allowed)
	}
}

func checkFields(t *testing.T, value any, allowed map[string]bool) {
	t.Helper()
	switch value := value.(type) {
	case []any:
		for _, item := range value {
			checkFields(t, item, allowed)
		}
	case map[string]any:
		for name, field := range value {
			if !allowed[name] {
				t.Errorf("undocumented field %q", name)
			}
			// These two hold the provider's own parameter names.
			if name != "input_schema" && name != "example" {
				checkFields(t, field, allowed)
			}
		}
	}
}

// documentedFields are the property names of the tool schemas in openapi.yaml.
func documentedFields(t *testing.T) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]any `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	fields := map[string]bool{"tools": true}
	var collect func(any)
	collect = func(node any) {
		switch node := node.(type) {
		case []any:
			for _, item := range node {
				collect(item)
			}
		case map[string]any:
			if properties, ok := node["properties"].(map[string]any); ok {
				for name := range properties {
					fields[name] = true
				}
			}
			for _, child := range node {
				collect(child)
			}
		}
	}
	for _, name := range []string{"Tool", "ToolDetail", "Price", "PriceLine"} {
		if doc.Components.Schemas[name] == nil {
			t.Fatalf("openapi.yaml has no schema %s", name)
		}
		collect(doc.Components.Schemas[name])
	}
	return fields
}

func TestConnectedFollowsTheKeysStateAndWorkspace(t *testing.T) {
	f := newToolFixture(t)
	svc := services.From(f.client.Context()).Accounts
	connected := func(token string) bool {
		t.Helper()
		var tool listedTool
		res := f.client.WithToken(token).GetJSON("/v1/tools/exa/search").AssertOK()
		if err := json.Unmarshal([]byte(res.Body), &tool); err != nil {
			t.Fatal(err)
		}
		return tool.Connected
	}

	other, otherOrg := tests.VerifiedUser(t, f.client)
	otherToken, _, err := svc.CreateKey(f.client.Context(), otherOrg, other.ID, "other", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !connected(f.token) || connected(otherToken) {
		t.Error("only the workspace that saved the key is connected")
	}
	actor := accounts.Actor{UserID: other.ID, Role: accounts.RoleOwner}
	if err := svc.DisableProviderKey(f.client.Context(), f.orgID, actor, f.providerKeyID); err != nil {
		t.Fatal(err)
	}
	if connected(f.token) {
		t.Error("a disabled key still counts as connected")
	}
}

// The API has its own host, so a link built from the request would point there.
func TestConnectURLIgnoresTheRequestsHost(t *testing.T) {
	f := newToolFixture(t, laraveltest.Env(map[string]string{"APP_URL": "https://app.example.test/"}))
	want := fmt.Sprintf("https://app.example.test/tools/hunter/email-finder?workspace=%d", f.orgID)
	client := f.client.WithToken(f.token)

	client.GetJSON("http://api.example.test/v1/tools/hunter/email-finder").AssertOK().
		AssertJSON(map[string]any{"connected": false, "connect_url": want})
	res := client.PostJSON("http://api.example.test/v1/tools/hunter/email-finder",
		map[string]any{"full_name": "Ada Lovelace", "domain": "example.com"})
	res.AssertStatus(http.StatusForbidden).AssertSee(url.PathEscape("email-finder"))
	if !strings.Contains(res.Body, want) {
		t.Errorf("the error doesn't link to %s: %s", want, res.Body)
	}
}
