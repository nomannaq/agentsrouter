package feature_test

import (
	"fmt"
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
