package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"app/database/factories"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/services"
	"app/tests"
)

func TestToolsPageListsAndFiltersTools(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	svc := services.From(client.Context())
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	if _, err := svc.Accounts.PutProviderKey(client.Context(), orgID, actor, "exa", []byte(connectionFixture)); err != nil {
		t.Fatal(err)
	}
	client = client.ActingAs(&owner)
	count := func(f catalog.Filter) int { return len(svc.Catalog.Search(f)) }
	all, people := count(catalog.Filter{}), count(catalog.Filter{Category: catalog.CategoryPeople})
	exa := count(catalog.Filter{ProviderID: "exa"})

	client.Get("/tools").AssertOK().AssertInertia("Tools").
		AssertPropCount("tools", all).AssertProp("total", all).AssertProp("can_manage", true).
		AssertProp("categories.0.value", "search").AssertProp("categories.0.count", count(catalog.Filter{Category: catalog.CategorySearch})).
		AssertProp("providers.exa.connected", true).AssertProp("providers.hunter.connected", false).
		AssertDontSee(connectionFixture)
	client.Get("/tools?q=google+maps").AssertProp("tools.0.category.value", "location").AssertProp("filters.q", "google maps")
	// The other categories keep their counts when one is chosen.
	client.Get("/tools?category=people").AssertPropCount("tools", people).AssertProp("total", all)
	client.Get("/tools?connected=true").AssertPropCount("tools", exa).AssertProp("total", exa)
	inEU := func(category catalog.Category) (n int) {
		for _, match := range svc.Catalog.Search(catalog.Filter{Category: category}) {
			if match.Provider.DataRegion == catalog.RegionEU {
				n++
			}
		}
		return n
	}
	euAll, euPeople := inEU(""), inEU(catalog.CategoryPeople)
	if euPeople == 0 || euPeople == people || euAll == all {
		t.Fatalf("the EU filter needs tools on both sides: %d of %d, %d of %d people", euAll, all, euPeople, people)
	}
	client.Get("/tools?eu=true").AssertPropCount("tools", euAll).AssertProp("total", euAll).AssertProp("filters.eu", true)
	client.Get("/tools?eu=true&category=people").AssertPropCount("tools", euPeople).AssertProp("total", euAll)
	client.Get("/tools?eu=true&connected=true").AssertPropCount("tools", 0)
	client.Get("/tools?q=xylophone").AssertPropCount("tools", 0).AssertPropCount("categories", 0)
	// A search that can't be one is ignored, like other filters that don't fit.
	for _, q := range []string{"%ff", strings.Repeat("a", 201)} {
		client.Get("/tools?q="+q).AssertOK().AssertPropCount("tools", all).AssertProp("filters.q", "")
	}
	// An old bookmark shows everything instead of failing.
	client.Get("/tools?category=gone&connected=maybe&eu=maybe").AssertOK().AssertPropCount("tools", all).AssertProp("filters.category", "")
}

func TestToolsPageShowsATool(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)

	client.Get("/tools/exa/search").AssertRedirect("/login")
	client = client.ActingAs(&owner)
	client.Get("/tools/exa/search").AssertOK().AssertInertia("Tool").AssertSee("Web search by Exa").
		AssertProp("tool.params.0.name", "query").AssertProp("tool.params.0.required", true).
		AssertProp("tool.example_charge_micro", 7000).AssertProp("tool.fixed_price", false).
		AssertProp("tool.call_url", "http://example.com/v1/tools/exa/search").
		AssertProp("provider.connected", false).AssertProp("provider.key_state", "").
		AssertPropMissing("tool.cost").AssertPropMissing("provider.auth").AssertDontSee("api.exa.ai")
	for _, path := range []string{"/tools/exa/nothing", "/tools/nobody/search", "/tools/decodo/scrape"} {
		client.Get(path).AssertNotFound()
	}
}

func TestToolParametersIncludeNestedOnes(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	client = client.ActingAs(&owner)

	client.Get("/tools/valyu/contents").AssertOK().
		AssertProp("tool.params.0.name", "urls").AssertProp("tool.params.0.type", "array").
		AssertProp("tool.params.1.name", "urls[]").AssertProp("tool.params.1.type", "string")
}

func TestAKeySavedFromTheToolsPageReturnsThere(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	const page = "/tools?category=search"
	form := url.Values{"provider_id": {"exa"}, "key": {connectionFixture}}

	client.ActingAs(&member).Get(page).AssertProp("can_manage", false)
	client.ActingAs(&member).From(page).Post("/connections", form).AssertForbidden()

	client = client.ActingAs(&owner)
	client.WithoutRedirects().From(page).Post("/connections", form).AssertRedirect(page)
	client.Get(page).AssertProp("providers.exa.connected", true).AssertFlash("status", "Key saved.")
	// A page on another site can't be the way back.
	client.WithoutRedirects().WithHeader("Referer", "https://evil.example/tools").Post("/connections", form).AssertRedirect(page)
}

func TestToolsPageShowsEachKeyState(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	svc := services.From(client.Context()).Accounts
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	id, err := svc.PutProviderKey(client.Context(), orgID, actor, "exa", []byte(connectionFixture))
	if err != nil {
		t.Fatal(err)
	}
	client = client.ActingAs(&owner)
	shows := func(state string, connected bool) {
		t.Helper()
		client.Get("/tools/exa/search").AssertProp("provider.key_state", state).AssertProp("provider.connected", connected)
	}

	shows("unverified", true)
	if err := svc.DisableProviderKey(client.Context(), orgID, actor, id); err != nil {
		t.Fatal(err)
	}
	shows("disabled", false)
	if err := svc.EnableProviderKey(client.Context(), orgID, actor, id); err != nil {
		t.Fatal(err)
	}
	keys, err := svc.ProviderKeys(client.Context(), orgID)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RecordProviderKeyUse(client.Context(), orgID, id, keys[0].CredentialRevision, catalog.KeyRejected); err != nil {
		t.Fatal(err)
	}
	shows("invalid", false)
}

func TestAConnectLinkAsksToSwitchWorkspace(t *testing.T) {
	client := tests.New(t)
	user, first := tests.VerifiedUser(t, client)
	second, err := tests.Accounts(t).CreateOrg(client.Context(), user.ID, "Second")
	if err != nil {
		t.Fatal(err)
	}
	_, foreign := tests.VerifiedUser(t, client)
	client = client.ActingAs(&user)
	link := func(workspace any) string { return fmt.Sprintf("/tools/exa/search?workspace=%v", workspace) }

	for _, path := range []string{"/tools/exa/search", link(first)} {
		client.Get(path).AssertOK().AssertProp("linked_workspace", nil)
	}
	// Opening the link changes nothing yet.
	client.Get(link(second)).AssertProp("linked_workspace.name", "Second").AssertProp("current_org_id", first)
	// Another customer's workspace looks the same as one that doesn't exist.
	for _, workspace := range []any{foreign, 1 << 60, "nope"} {
		client.Get(link(workspace)).AssertOK().AssertProp("linked_workspace.id", 0).AssertProp("linked_workspace.name", "")
	}

	client.WithoutRedirects().From(link(second)).Post(fmt.Sprintf("/orgs/%d/switch?back", second), nil).AssertRedirect(link(second))
	client.Get(link(second)).AssertProp("linked_workspace", nil).AssertProp("current_org_id", second)
	client.WithoutRedirects().WithHeader("Referer", "https://evil.example/").Post(fmt.Sprintf("/orgs/%d/switch?back", first), nil).
		AssertRedirect(link(second))
}
