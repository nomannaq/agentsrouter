package feature_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"app/internal/accounts"
	"app/tests"
)

func TestKeysUsedFromTheWrongAddressAreOnTheSecurityPage(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	secret, id, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "ci", nil, accounts.OnlyFrom([]string{"203.0.113.7"}))
	if err != nil {
		t.Fatal(err)
	}
	client.WithIP("198.51.100.9").WithToken(secret).GetJSON("/v1/key").AssertForbidden()
	client.WithIP("192.0.2.1").WithToken(secret).PostJSON("/v1/mcp", map[string]any{}).AssertForbidden()
	client.WithIP("203.0.113.7").WithToken(secret).GetJSON("/v1/key").AssertOK()

	as := client.NewBrowser().ActingAs(&owner)
	as.Get("/security").AssertInertia("Security").AssertPropCount("refused", 2).
		AssertProp("refused.0.key_name", "ci").AssertProp("refused.0.status", "active").AssertSee("198.51.100.9").AssertSee("192.0.2.1")

	member := join(t, client, orgID, accounts.RoleMember)
	client.NewBrowser().ActingAs(&member).Get("/security").AssertOK().
		AssertProp("can_manage", false).AssertPropCount("refused", 0).AssertDontSee("198.51.100.9")
	outsider, _ := tests.VerifiedUser(t, client)
	client.NewBrowser().ActingAs(&outsider).Get("/security").AssertPropCount("refused", 0)

	// Deleting from there returns there.
	as.WithoutRedirects().From("/security").Delete(fmt.Sprintf("/keys/%d", id)).AssertRedirect("/security")
	as.Get("/security").AssertProp("refused.0.status", "deleted")
}

func TestTheAuditLogSaysWhatAKeyWasLimitedTo(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	_, id, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&owner)
	page := fmt.Sprintf("/keys/%d", id)
	limited := map[string]any{"from": "listed", "addresses": "203.0.113.7"}

	as.PatchJSON(page, map[string]any{"from": "anywhere"})
	as.Get("/audit").AssertProp("events.0.action", "key.created") // Nothing changed.
	as.PatchJSON(page, limited)
	as.PatchJSON(page, limited)
	as.Get("/audit").AssertPropCount("events", 3).
		AssertPropCount("events.0.list.before", 0).AssertProp("events.0.list.after.0", "203.0.113.7")
	as.PatchJSON(page, map[string]any{"from": "anywhere"})
	as.Get("/audit").AssertPropCount("events", 4).
		AssertProp("events.0.list.before.0", "203.0.113.7").AssertPropCount("events.0.list.after", 0)

	as.PatchJSON(page+"/tools", map[string]any{"tools": "chosen", "categories": []string{"search"}})
	as.Get("/audit").AssertProp("events.0.action", "key.tools_changed").AssertProp("events.0.list.after.0", "Web search")
	as.PatchJSON(page+"/tools", map[string]any{"tools": "every"})
	as.Get("/audit").AssertProp("events.0.list.before.0", "Web search").AssertPropCount("events.0.list.after", 0)
}

func TestSecretsInResultsAreRemovedAndShown(t *testing.T) {
	f := newToolFixture(t)
	key := "ghp_" + strings.Repeat("a1B2c3D4e", 4) // Made up.
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("ETag", `"a"`)
		_, _ = io.WriteString(w, `{"items":[{"body":"token `+key+`"}]}`)
	}))
	t.Cleanup(upstream.Close)
	f.useProvider(toolProvider(), upstream, toolCredentials(f.credential))
	const clean = `{"items":[{"body":"token [secret removed: github-pat]"}]}`

	res := f.post(toolPath, `{"q":"a"}`)
	f.assertCall(t, res, http.StatusOK)
	if res.Body != clean || res.Header.Get("X-AR-Secrets") != "redacted" || res.Header.Get("ETag") != "" {
		t.Errorf("got %s, headers %v", res.Body, res.Header)
	}
	if length := res.Header.Get("Content-Length"); length != "" && length != strconv.Itoa(len(clean)) {
		t.Errorf("Content-Length: got %s, want %d", length, len(clean))
	}
	got := f.mcpTool(t, newestMCP, "call_tool", map[string]any{"tool": "demo/search", "arguments": map[string]string{"q": "a"}})
	if got.text() != clean || got.Meta["agentsrouter.io/secrets"] != "redacted" {
		t.Errorf("MCP: got %+v", got)
	}

	admin := join(t, f.client, f.orgID, accounts.RoleAdmin)
	page := f.client.NewBrowser().ActingAs(&admin).Get("/security").AssertInertia("Security").AssertPropCount("findings", 2).
		AssertProp("findings.0.rule", "github-pat").AssertProp("findings.0.place", "/items/0/body").
		AssertProp("findings.0.removed", true).AssertProp("findings.0.key_name", "tool caller")
	page.AssertDontSee(key)
	member := join(t, f.client, f.orgID, accounts.RoleMember)
	f.client.NewBrowser().ActingAs(&member).Get("/security").AssertPropCount("findings", 0).AssertDontSee("github-pat")
	outsider, _ := tests.VerifiedUser(t, f.client)
	f.client.NewBrowser().ActingAs(&outsider).Get("/security").AssertPropCount("findings", 0)

	// Someone turns it off, and the next result is as the provider sent it.
	f.client.NewBrowser().ActingAs(&admin).PatchJSON("/settings", map[string]any{"remove_secrets": "false"})
	res = f.post(toolPath, `{"q":"a"}`)
	if !strings.Contains(res.Body, key) || res.Header.Get("X-AR-Secrets") != "unchecked" || res.Header.Get("ETag") == "" {
		t.Errorf("turned off: got %s, headers %v", res.Body, res.Header)
	}
}

func TestTurningSecretRemovalOffAndOn(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	as := client.NewBrowser().ActingAs(&owner)
	on := map[string]any{"remove_secrets": "true"}

	as.Get("/settings").AssertProp("remove_secrets", true).AssertProp("can_manage_security", true)
	as.PatchJSON("/settings", on)
	as.PatchJSON("/settings", map[string]any{}).AssertUnprocessable() // Another form must not turn it off.
	as.Get("/audit").AssertPropCount("events", 1)                     // Nothing changed.
	as.PatchJSON("/settings", map[string]any{"remove_secrets": "false"})
	as.PatchJSON("/settings", map[string]any{"remove_secrets": "false"})
	as.Get("/settings").AssertProp("remove_secrets", false)
	as.Get("/audit").AssertPropCount("events", 2).AssertProp("events.0.action", "secret_removal.disabled").AssertProp("events.0.actor_name", owner.Name)
	as.PatchJSON("/settings", on)
	as.Get("/audit").AssertPropCount("events", 3).AssertProp("events.0.action", "secret_removal.enabled")

	member := join(t, client, orgID, accounts.RoleMember)
	asMember := client.NewBrowser().ActingAs(&member)
	asMember.PatchJSON("/settings", map[string]any{"remove_secrets": "false"}).AssertForbidden()
	asMember.Get("/settings").AssertProp("remove_secrets", true).AssertProp("can_manage_security", false)
	outsider, _ := tests.VerifiedUser(t, client)
	client.NewBrowser().ActingAs(&outsider).PatchJSON("/settings", map[string]any{"remove_secrets": "false"})
	as.Get("/settings").AssertProp("remove_secrets", true)
}
