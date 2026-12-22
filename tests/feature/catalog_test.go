package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"app/database/factories"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/services"
	"app/tests"
)

func TestCatalogListsAndFiltersTools(t *testing.T) {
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

	client.Get("/catalog").AssertOK().AssertInertia("Catalog").
		AssertPropCount("tools", all).AssertProp("total", all).AssertProp("can_manage", true).
		AssertProp("categories.0.value", "search").AssertProp("categories.0.count", count(catalog.Filter{Category: catalog.CategorySearch})).
		AssertProp("providers.exa.connected", true).AssertProp("providers.hunter.connected", false).
		AssertDontSee(connectionFixture)
	client.Get("/catalog?q=google+maps").AssertProp("tools.0.category.value", "location").AssertProp("filters.q", "google maps")
	// The other categories keep their counts when one is chosen.
	client.Get("/catalog?category=people").AssertPropCount("tools", people).AssertProp("total", all)
	client.Get("/catalog?connected=true").AssertPropCount("tools", exa).AssertProp("total", exa)
	client.Get("/catalog?q=xylophone").AssertPropCount("tools", 0).AssertPropCount("categories", 0)
	// A search that can't be one is ignored, like other filters that don't fit.
	for _, q := range []string{"%ff", strings.Repeat("a", 201)} {
		client.Get("/catalog?q="+q).AssertOK().AssertPropCount("tools", all).AssertProp("filters.q", "")
	}
	// An old bookmark shows everything instead of failing.
	client.Get("/catalog?category=gone&connected=maybe").AssertOK().AssertPropCount("tools", all).AssertProp("filters.category", "")
}

func TestCatalogShowsATool(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)

	client.Get("/catalog/exa/search").AssertRedirect("/login")
	client = client.ActingAs(&owner)
	client.Get("/catalog/exa/search").AssertOK().AssertInertia("Tool").AssertSee("Web search by Exa").
		AssertProp("tool.params.0.name", "query").AssertProp("tool.params.0.required", true).
		AssertProp("tool.example_charge_micro", 7000).AssertProp("tool.fixed_price", false).
		AssertProp("tool.call_url", "http://example.com/v1/tools/exa/search").
		AssertProp("provider.connected", false).AssertProp("provider.key_state", "").
		AssertPropMissing("tool.cost").AssertPropMissing("provider.auth").AssertDontSee("api.exa.ai")
	for _, path := range []string{"/catalog/exa/nothing", "/catalog/nobody/search", "/catalog/decodo/scrape"} {
		client.Get(path).AssertNotFound()
	}
}

func TestToolParametersIncludeNestedOnes(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	client = client.ActingAs(&owner)

	client.Get("/catalog/valyu/contents").AssertOK().
		AssertProp("tool.params.0.name", "urls").AssertProp("tool.params.0.type", "array").
		AssertProp("tool.params.1.name", "urls[]").AssertProp("tool.params.1.type", "string")
}

func TestAKeySavedFromTheCatalogReturnsThere(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	const page = "/catalog?category=search"
	form := url.Values{"provider_id": {"exa"}, "key": {connectionFixture}}

	client.ActingAs(&member).Get(page).AssertProp("can_manage", false)
	client.ActingAs(&member).From(page).Post("/connections", form).AssertForbidden()

	client = client.ActingAs(&owner)
	client.WithoutRedirects().From(page).Post("/connections", form).AssertRedirect(page)
	client.Get(page).AssertProp("providers.exa.connected", true).AssertFlash("status", "Key saved.")
	// A page on another site can't be the way back.
	client.WithoutRedirects().WithHeader("Referer", "https://evil.example/catalog").Post("/connections", form).AssertRedirect(page)
}

func TestCatalogShowsEachKeyState(t *testing.T) {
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
		client.Get("/catalog/exa/search").AssertProp("provider.key_state", state).AssertProp("provider.connected", connected)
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
