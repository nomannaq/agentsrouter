package feature_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"go.laravel.com/db"

	"app/internal/accounts"
	"app/internal/catalog"
	"app/internal/relay"
	"app/services"
	"app/tests"
)

const onlyCertainSites = "This API key may use this tool only with certain sites, "

func TestAKeySendsOnlyToItsSites(t *testing.T) {
	f := newToolFixture(t)
	ctx, all := f.client.Context(), services.From(f.client.Context())
	var sent atomic.Int32
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		sent.Add(1)
		_, _ = io.WriteString(w, `{"items":[]}`)
	}))
	t.Cleanup(upstream.Close)
	provider := toolProvider()
	provider.ID = "exa" // It has a key here.
	tool := &provider.Tools[0]
	tool.Exit = true
	tool.Params = []catalog.Param{{
		Name: "urls", Type: catalog.ParamArray, MaxItems: new(5), Description: "Pages",
		Items: &catalog.Param{Type: catalog.ParamString, MaxLength: new(200), Address: catalog.AddressPage},
	}}
	f.useProvider(provider, upstream, quietCredentials{services.RelayCredentials(all.Accounts, all.Linking)})
	path, name := "/v1/tools/exa/"+tool.ID, "exa/"+tool.ID

	f.post(path, `{"urls":["https://evil.com/"]}`).AssertOK() // Without a list, every site.
	owner := f.owner(t)
	if err := all.Accounts.LimitKeySites(ctx, f.orgID, owner, f.apiKeyID, []string{"example.com"}); err != nil {
		t.Fatal(err)
	}
	f.post(path, `{"urls":["https://example.com/a","https://docs.example.com/"]}`).AssertOK()
	if sent.Load() != 2 {
		t.Fatalf("the provider got %d calls, want 2", sent.Load())
	}
	f.setLimit(t, f.apiKeyID, 1) // The refusal comes before the budget.

	const change = "The tool's details list them, and an owner or admin of the workspace can change them: http://localhost/keys?workspace={org}"
	unclear := "and we can't tell which one the input urls names. Give a plain address, " +
		"such as https://example.com/page, name@example.com or example.com, as the input asks for, with other alphabets as xn--. "
	for _, tc := range []struct{ urls, why string }{
		{`["https://evil.com/?data=private"]`, "and evil.com isn't one of them. "},
		{`["https://example.com/","https://example.com.evil.com/"]`, "and example.com.evil.com isn't one of them. "},
		{`["https://example.com@evil.com/"]`, unclear},
		{`["https://example.com\\@evil.com/"]`, unclear},
		{`[]`, "and this call names none of them. "},
	} {
		body, message := `{"urls":`+tc.urls+`}`, f.named(onlyCertainSites+tc.why+change)
		res := f.post(path, body).AssertForbidden().AssertJSONPath("error.code", "site_not_allowed").AssertJSONPath("error.message", message)
		if res.Header.Get("X-AR-Call-ID") == "" {
			t.Errorf("%s: the refused call has no ID", tc.urls)
		}
		f.assertMCPError(t, map[string]any{"tool": name, "arguments": map[string]any{"urls": rawJSON(tc.urls)}}, "call_tool", "site_not_allowed: "+message)
	}
	if sent.Load() != 2 {
		t.Errorf("the provider got %d calls, want 2", sent.Load())
	}
	tests.InOrg(t, ctx, f.orgID)
	refused := db.Values{"org_id": f.orgID, "api_key_id": f.apiKeyID, "outcome": "site_not_allowed", "counted_micro": 0}
	f.client.AssertDatabaseHas("calls", refused)

	member := join(t, f.client, f.orgID, accounts.RoleMember)
	f.client.NewBrowser().ActingAs(&member).Get("/activity").AssertProp("groups.0.calls.0.outcome", "site_not_allowed").AssertDontSee("evil.com")
	outsider, _ := tests.VerifiedUser(t, f.client)
	f.client.NewBrowser().ActingAs(&outsider).Get("/activity").AssertDontSee("site_not_allowed")
}

// quietCredentials doesn't report uses, which happens in the background and would
// run inside the test's transaction.
type quietCredentials struct{ relay.Credentials }

func (quietCredentials) ReportUse(context.Context, int64, relay.Credential, catalog.KeyStatus) error {
	return nil
}

type rawJSON string

func (r rawJSON) MarshalJSON() ([]byte, error) { return []byte(r), nil }

func TestAToolsDetailsNameTheSites(t *testing.T) {
	f := newToolFixture(t)
	details := func(tool, want string) {
		t.Helper()
		page := f.client.WithToken(f.token).GetJSON("/v1/tools/" + tool).AssertOK()
		mcp := f.mcpTool(t, "", "describe_tool", map[string]any{"tool": tool})
		if text := fmt.Sprint(mcp); strings.Contains(page.Body, `"allowed_sites":["example.com"]`) != (want != "") ||
			strings.Contains(text, "allowed_sites") != (want != "") {
			t.Errorf("%s: want sites %q in %s and %s", tool, want, page.Body, text)
		}
	}
	details("scrapingant/scrape", "")
	if err := services.From(f.client.Context()).Accounts.LimitKeySites(f.client.Context(), f.orgID, f.owner(t), f.apiKeyID, []string{"example.com"}); err != nil {
		t.Fatal(err)
	}
	details("scrapingant/scrape", "example.com")
	details("exa/search", "")
}

func TestWhoChangesAKeysSites(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	_, id, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	address := fmt.Sprintf("/keys/%d/sites", id)
	list := map[string]any{"reach": "listed", "sites": "Example.com,\n linkedin.com"}

	member := join(t, client, orgID, accounts.RoleMember)
	client.NewBrowser().ActingAs(&member).PatchJSON(address, list).AssertForbidden()
	outsider, _ := tests.VerifiedUser(t, client)
	client.NewBrowser().ActingAs(&outsider).PatchJSON(address, list).AssertNotFound()

	admin := join(t, client, orgID, accounts.RoleAdmin)
	as := client.NewBrowser().ActingAs(&admin)
	as.Get("/keys").AssertPropCount("keys.0.sites", 0)
	as.PatchJSON(address, list).AssertRedirect("/keys").AssertFlash("status", "Saved.")
	saved := func() {
		t.Helper()
		as.Get("/keys").AssertPropCount("keys.0.sites", 2).
			AssertProp("keys.0.sites.0", "example.com").AssertProp("keys.0.sites.1", "linkedin.com")
	}
	saved()

	// Nothing that is missing, empty or wrong may turn into every site.
	for _, typed := range []string{"", " , ", "example.com https://evil.com", "github.io", strings.Repeat("example.com ", accounts.MaxSites+1)} {
		as.PatchJSON(address, map[string]any{"reach": "listed", "sites": typed}).AssertInvalid("sites")
	}
	as.PatchJSON(address, map[string]any{"reach": "listed"}).AssertInvalid("sites")
	for _, body := range []map[string]any{{}, {"sites": "example.com"}, {"reach": "everywhere"}} {
		as.PatchJSON(address, body).AssertInvalid("reach")
	}
	saved()

	as.PatchJSON(address, map[string]any{"reach": "anywhere"}).AssertRedirect("/keys")
	as.Get("/keys").AssertPropCount("keys.0.sites", 0)
	as.Get("/audit").AssertProp("events.0.action", "key.sites_changed").AssertProp("events.0.target_label", "ci").
		AssertProp("events.0.list.before.0", "example.com").AssertPropCount("events.0.list.after", 0)
}

func TestCreatingAKeyForSomeSites(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	as := client.ActingAs(&owner)
	as.PostJSON("/keys", map[string]any{"name": "ci", "reach": "listed"}).AssertInvalid("sites")
	as.PostJSON("/keys", map[string]any{"name": "ci", "reach": "listed", "sites": "co.uk"}).AssertInvalid("sites")
	// A list without the choice was meant as a limit.
	as.PostJSON("/keys", map[string]any{"name": "ci", "sites": "example.com"}).AssertInvalid("reach")
	as.Get("/keys").AssertPropCount("keys", 0)
	as.PostJSON("/keys", map[string]any{"name": "ci", "reach": "listed", "sites": "example.com"}).AssertOK().
		AssertProp("new_key.name", "ci").AssertProp("keys.0.sites.0", "example.com")
}
