package feature_test

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/internal/accounts"
	"app/tests"
)

func TestAKeyWorksOnlyFromItsAddresses(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	secret, keyID, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "ci", nil,
		accounts.OnlyFrom([]string{"203.0.113.7", "2001:db8:1::/48"}))
	if err != nil {
		t.Fatal(err)
	}

	thief := client.WithIP("198.51.100.9").WithToken(secret)
	refused := map[string]any{"error": map[string]any{"code": "address_not_allowed"}}
	thief.GetJSON("/v1/key").AssertForbidden().AssertJSON(refused).AssertSee("198.51.100.9").AssertSee("/keys").AssertDontSee("203.0.113.7")
	thief.GetJSON("/v1/tools").AssertForbidden().AssertJSON(refused)
	thief.PostJSON("/v1/tools/exa/search", map[string]any{"query": "x"}).AssertForbidden().AssertJSON(refused)
	thief.PostJSON("/v1/mcp", map[string]any{}).AssertForbidden().AssertJSON(refused)
	// Refused requests aren't use of the key.
	tests.InOrg(t, client.Context(), orgID)
	client.AssertDatabaseHas("api_keys", db.Values{"id": keyID, "last_used_at": nil})
	client.AssertDatabaseCount("calls", 0)

	client.WithIP("203.0.113.7").WithToken(secret).GetJSON("/v1/key").AssertOK()
	client.WithIP("2001:db8:1::5").WithToken(secret).GetJSON("/v1/key").AssertOK()
}

// Whoever stole a key can't use up its owner's requests, and a key that is used
// from the wrong place doesn't lock out the others there.
func TestRefusedAddressesCountForNobody(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	owner, orgID := tests.VerifiedUser(t, client)
	limited, _, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "limited", nil, accounts.OnlyFrom([]string{"203.0.113.7"}))
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "other", nil)
	if err != nil {
		t.Fatal(err)
	}
	elsewhere := client.WithIP("198.51.100.9")
	for range 15 {
		elsewhere.WithToken(limited).GetJSON("/v1/key").AssertForbidden()
	}
	elsewhere.WithToken(other).GetJSON("/v1/key").AssertOK()
	for range 120 {
		client.WithIP("203.0.113.7").WithToken(limited).GetJSON("/v1/key").AssertOK()
	}
}

// The visitor counts, and not the proxies in front of us or a forged header.
func TestAKeysAddressesBehindProxies(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "10.0.0.0/8"}))
	owner, orgID := tests.VerifiedUser(t, client)
	secret, _, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "ci", nil, accounts.OnlyFrom([]string{"203.0.113.7"}))
	if err != nil {
		t.Fatal(err)
	}
	from := func(peer, forwarded string, status int) {
		t.Helper()
		client.WithIP(peer).WithHeader("X-Forwarded-For", forwarded).WithToken(secret).GetJSON("/v1/key").AssertStatus(status)
	}
	from("10.0.0.5", "203.0.113.7", http.StatusOK)
	from("10.0.0.5", "198.51.100.9", http.StatusForbidden)
	from("10.0.0.5", "203.0.113.7, 198.51.100.9", http.StatusForbidden)
	from("198.51.100.9", "203.0.113.7", http.StatusForbidden)
}

// Anyone can run code on Cloudflare that calls us with a made-up
// X-Forwarded-For. Cloudflare adds that code's own address to it, which must
// count as the visitor and not as one of our proxies.
func TestACloudflareWorkerCantPretendToBeAnAddress(t *testing.T) {
	example, err := os.ReadFile("../../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	_, line, found := strings.Cut(string(example), "\n# TRUSTED_PROXIES=")
	if !found {
		t.Fatal(".env.example suggests no proxies")
	}
	suggested, _, _ := strings.Cut(line, "\n")

	client := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": suggested}))
	owner, orgID := tests.VerifiedUser(t, client)
	secret, _, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "ci", nil, accounts.OnlyFrom([]string{"203.0.113.7"}))
	if err != nil {
		t.Fatal(err)
	}
	balancer := client.WithIP("10.0.0.5").WithToken(secret)
	balancer.WithHeader("X-Forwarded-For", "203.0.113.7, 173.245.48.1").GetJSON("/v1/key").AssertOK()
	balancer.WithHeader("X-Forwarded-For", "203.0.113.7, 2a06:98c0:3600::103, 173.245.48.1").GetJSON("/v1/key").
		AssertForbidden().AssertSee("2a06:98c0:3600::103")
}

func TestWhoChangesAKeysAddresses(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	secret, id, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	address := fmt.Sprintf("/keys/%d", id)
	list := map[string]any{"from": "listed", "addresses": "203.0.113.7,\n198.51.100.20/24"}

	member := join(t, client, orgID, accounts.RoleMember)
	client.NewBrowser().ActingAs(&member).PatchJSON(address, list).AssertForbidden()
	outsider, _ := tests.VerifiedUser(t, client)
	client.NewBrowser().ActingAs(&outsider).PatchJSON(address, list).AssertNotFound()

	admin := join(t, client, orgID, accounts.RoleAdmin)
	as := client.NewBrowser().ActingAs(&admin)
	as.Get("/keys").AssertPropCount("keys.0.addresses", 0)
	as.PatchJSON(address, list).AssertRedirect("/keys").AssertFlash("status", "Saved.")
	saved := func() {
		t.Helper()
		as.Get("/keys").AssertPropCount("keys.0.addresses", 2).
			AssertProp("keys.0.addresses.0", "198.51.100.0/24").AssertProp("keys.0.addresses.1", "203.0.113.7")
	}
	saved()
	client.WithIP("192.0.2.1").WithToken(secret).GetJSON("/v1/key").AssertForbidden()

	// Nothing that is missing, empty or wrong may turn into anywhere.
	for _, typed := range []string{"", " , ", "203.0.113.7 nonsense", strings.Repeat("203.0.113.7 ", accounts.MaxAddresses+1)} {
		as.PatchJSON(address, map[string]any{"from": "listed", "addresses": typed}).AssertInvalid("addresses")
	}
	as.PatchJSON(address, map[string]any{"from": "listed"}).AssertInvalid("addresses")
	for _, body := range []map[string]any{{}, {"addresses": "203.0.113.7"}, {"from": "everywhere"}} {
		as.PatchJSON(address, body).AssertInvalid("from")
	}
	saved()

	as.PatchJSON(address, map[string]any{"from": "anywhere"}).AssertRedirect("/keys")
	as.Get("/keys").AssertPropCount("keys.0.addresses", 0)
	client.WithIP("192.0.2.1").WithToken(secret).GetJSON("/v1/key").AssertOK()
	as.Get("/audit").AssertProp("events.0.action", "key.addresses_changed").AssertProp("events.0.target_label", "ci")

	if err := tests.Accounts(t).RevokeKey(client.Context(), orgID, owner.ID, id); err != nil {
		t.Fatal(err)
	}
	as.PatchJSON(address, list).AssertNotFound()
}

func TestCreatingAKeyForSomeAddresses(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	as := client.ActingAs(&owner)
	as.PostJSON("/keys", map[string]any{"name": "ci", "from": "listed"}).AssertInvalid("addresses")
	as.PostJSON("/keys", map[string]any{"name": "ci", "from": "listed", "addresses": "localhost"}).AssertInvalid("addresses")
	// A list without the choice was meant as a limit.
	as.PostJSON("/keys", map[string]any{"name": "ci", "addresses": "203.0.113.7"}).AssertInvalid("from")
	as.Get("/keys").AssertPropCount("keys", 0)
	as.PostJSON("/keys", map[string]any{"name": "ci", "from": "listed", "addresses": "203.0.113.7"}).AssertOK().
		AssertProp("new_key.name", "ci").AssertProp("keys.0.addresses.0", "203.0.113.7")
}
