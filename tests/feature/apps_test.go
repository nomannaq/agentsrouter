package feature_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/internal/relay"
	"app/models"
	"app/services"
	"app/tests"
)

const (
	appsPage       = "/tools/apps"
	githubCallback = "/tools/apps/github/callback"
	githubIssue    = "/v1/tools/github/get-issue"
)

// fakeGitHub signs everyone in as octocat, with a new token each time.
type fakeGitHub struct {
	server    *httptest.Server
	exchanges int
	cancelled []string
	// refuse makes the token endpoint refuse, and revoked the API.
	refuse, revoked bool
	// reported gets a value when a completed call has been recorded as used.
	reported chan error
}

func newFakeGitHub(t *testing.T, client *laraveltest.Client) *fakeGitHub {
	t.Helper()
	f := &fakeGitHub{reported: make(chan error, 1)}
	f.server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch path := r.URL.Path; {
		case path == "/login/oauth/access_token" && f.refuse:
			_, _ = io.WriteString(w, `{"error":"bad_refresh_token"}`)
		case path == "/login/oauth/access_token":
			f.exchanges++
			_, _ = fmt.Fprintf(w, `{"access_token":"ghu_%d","refresh_token":"ghr_%d","expires_in":28800}`, f.exchanges, f.exchanges)
		case path == "/user":
			_, _ = io.WriteString(w, `{"login":"octocat"}`)
		case strings.HasPrefix(path, "/applications/"):
			body, _ := io.ReadAll(r.Body)
			f.cancelled = append(f.cancelled, string(body))
			w.WriteHeader(http.StatusNoContent)
		case f.revoked:
			w.WriteHeader(http.StatusUnauthorized)
		default:
			_ = json.NewEncoder(w).Encode(map[string]string{
				"path": path, "version": r.Header.Get("X-GitHub-Api-Version"), "token": r.Header.Get("Authorization"),
			})
		}
	}))
	t.Cleanup(f.server.Close)

	svc := services.From(client.Context())
	roots := f.server.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	svc.Linking.UseServer(f.server.Listener.Addr().String(), roots)
	provider, ok := svc.Catalog.Provider("github")
	if !ok {
		t.Fatal("GitHub isn't offered in tests")
	}
	provider.BaseURL = f.server.URL
	svc.Relay = relay.New([]catalog.Provider{provider}, observedToolCredentials{services.RelayCredentials(svc.Accounts, svc.Linking), f.reported}, services.RelayBudgets(svc.Billing), services.RelayScreener(svc.Security), 4)
	svc.Relay.TrustRoots("github", roots)

	return f
}

// signIn starts at our page and returns the address GitHub would send the person back to.
func signIn(t *testing.T, browser *laraveltest.Client) string {
	t.Helper()
	res := browser.WithoutRedirects().Post(appsPage+"/github", nil)
	address, err := url.Parse(res.Header.Get("Location"))
	if err != nil || address.Host != "github.com" {
		t.Fatalf("status %d sends to %q, %v", res.Status, res.Header.Get("Location"), err)
	}
	query := address.Query()
	if query.Get("redirect_uri") != "http://localhost"+githubCallback || query.Get("state") == "" {
		t.Errorf("sign-in address %s", address)
	}

	return githubCallback + "?code=a-code&state=" + query.Get("state")
}

func linkedAccounts(t *testing.T, client *laraveltest.Client, orgID int64) []accounts.LinkedAccount {
	t.Helper()
	linked, err := services.From(client.Context()).Accounts.LinkedAccounts(client.Context(), orgID)
	if err != nil {
		t.Fatal(err)
	}

	return linked
}

func join(t *testing.T, client *laraveltest.Client, orgID int64, role accounts.Role) models.User {
	t.Helper()
	user := client.Create(factories.User)
	tests.InOrg(t, client.Context(), orgID)
	if _, err := db.Exec(client.Context(), "insert into memberships (org_id, user_id, role, created_at, updated_at) values (?, ?, ?, now(), now())",
		orgID, user.ID, string(role)); err != nil {
		t.Fatal(err)
	}

	return user
}

func TestConnectGitHubAndCallIt(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	github := newFakeGitHub(t, client)
	svc := services.From(client.Context())
	token, keyID, err := svc.Accounts.CreateKey(client.Context(), orgID, owner.ID, "my agent", nil)
	if err != nil {
		t.Fatal(err)
	}
	args := map[string]any{"owner": "cli", "repo": "cli", "issue_number": 7}
	call := func() *webtest.Response {
		res := client.WithToken(token).WithHeader("Accept", "application/json").PostJSON(githubIssue, args)
		if res.Header.Get("X-AR-Guard") == "" {
			return res // It didn't reach GitHub.
		}
		if err := <-github.reported; err != nil {
			t.Error(err)
		}
		return res
	}
	needsAccount := func() {
		t.Helper()
		call().AssertStatus(http.StatusForbidden).AssertJSONPath("error.code", "credential_required").
			AssertSee("must sign in to GitHub").AssertSee(fmt.Sprintf("/tools/github/get-issue?workspace=%d", orgID))
		client.WithToken(token).Get("/v1/tools/github/get-issue").AssertJSONPath("connected", false)
	}

	browser := client.NewBrowser().ActingAs(&owner)
	browser.Get(appsPage).AssertOK().AssertProp("apps.0.id", "github").AssertProp("apps.0.account", nil).
		AssertProp("apps.0.manage_url", "https://github.com/apps/test-app/installations/new").
		AssertProp("keys.0.id", keyID).AssertProp("waiting_for_approval", false)
	browser.Get(appsPage+"?setup_action=request&installation_id=1").AssertProp("waiting_for_approval", true)
	needsAccount()

	browser.Get(signIn(t, browser)).AssertRedirect(appsPage).AssertFlash("status", "GitHub is connected. Now choose which of your agents and keys may use it.")
	page := browser.Get(appsPage).AssertProp("apps.0.account.label", "octocat").AssertProp("apps.0.account.state", "active").
		AssertPropCount("apps.0.account.key_ids", 0).AssertPropCount("others", 0)
	page.AssertDontSee("ghu_").AssertDontSee("ghr_")
	browser.Get("/tools/github/get-issue").AssertProp("provider.connected", true).AssertProp("provider.uses_account", true)
	needsAccount() // Connected, but this key may not use it yet.

	id := linkedAccounts(t, client, orgID)[0].ID
	browser.PatchJSON(fmt.Sprintf("%s/%d", appsPage, id), map[string]any{"key_ids": []int64{keyID}}).AssertRedirect(appsPage)
	client.WithToken(token).Get("/v1/tools/github/get-issue").AssertJSONPath("connected", true).
		AssertJSONPath("price.fixed", true).AssertJSONPath("price.example_max_micro", 0)
	call().AssertOK().AssertJSONPath("path", "/repos/cli/cli/issues/7").AssertJSONPath("version", "2026-03-10").
		AssertJSONPath("token", "Bearer [REDACTED]") // The token was sent, and an echo of it isn't passed on.
	tests.InOrg(t, client.Context(), orgID)
	client.AssertDatabaseHas("calls", db.Values{
		"org_id": orgID, "api_key_id": keyID, "provider_id": "github", "outcome": "completed",
		"provider_key_id": nil, "credential_revision": 1, "counted_micro": 0,
	})

	// GitHub rejects the token before its time. The agent sees that once.
	github.revoked = true
	call().AssertStatus(http.StatusUnauthorized)
	github.revoked = false
	call().AssertOK()
	client.AssertDatabaseHas("calls", db.Values{"org_id": orgID, "provider_id": "github", "credential_revision": 2})

	// Eight hours later the token has ended. The next call gets a new one first.
	client.Travel(8 * time.Hour)
	call().AssertOK()
	client.AssertDatabaseHas("calls", db.Values{"org_id": orgID, "provider_id": "github", "credential_revision": 3})

	// The person removed us at GitHub: refreshing is refused, and they are told to sign in again.
	client.Travel(8 * time.Hour)
	github.refuse = true
	needsAccount()
	browser = client.NewBrowser().ActingAs(&owner)
	browser.Get(appsPage).AssertProp("apps.0.account.state", "expired")
	github.refuse = false
	browser.Get(signIn(t, browser)).AssertRedirect(appsPage)
	call().AssertOK() // The key was allowed before, and it is the same GitHub account.

	browser.Delete(fmt.Sprintf("%s/%d", appsPage, id)).AssertRedirect(appsPage)
	needsAccount()
	if len(github.cancelled) != 1 || github.cancelled[0] != `{"access_token":"ghu_4"}` {
		t.Errorf("cancelled %v", github.cancelled)
	}
	browser.Get("/audit").AssertProp("events.0.action", "account.unlinked").AssertProp("events.0.target_label", "GitHub").
		AssertProp("events.0.owner_name", nil).AssertProp("events.1.action", "account.linked")
}

func TestASignInWorksOnceForWhoStartedIt(t *testing.T) {
	const ended = "That sign-in has ended. Start it again from here."
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	github := newFakeGitHub(t, client)
	refused := func(browser *laraveltest.Client, address, message string) {
		t.Helper()
		browser.Get(address).AssertRedirect(appsPage).AssertFlash("error", message)
		if n := len(linkedAccounts(t, client, orgID)); n != 0 {
			t.Fatalf("%s linked %d accounts", address, n)
		}
	}

	victim := client.NewBrowser().ActingAs(&owner)
	refused(victim, githubCallback+"?code=stolen&state=", ended)
	refused(victim, githubCallback+"?code=stolen&state=made-up", ended)

	// A link from someone else's sign-in, whose GitHub account the victim would get.
	attacker := join(t, client, orgID, accounts.RoleAdmin)
	theirs := signIn(t, client.NewBrowser().ActingAs(&attacker))
	refused(victim, theirs, ended)
	own := signIn(t, victim)
	refused(victim, theirs, ended)
	refused(victim, own, ended) // A wrong answer ends the attempt too.

	late := signIn(t, victim)
	client.Travel(10 * time.Minute)
	victim = client.NewBrowser().ActingAs(&owner)
	refused(victim, late, ended)

	second, err := services.From(client.Context()).Accounts.CreateOrg(client.Context(), owner.ID, "Second")
	if err != nil {
		t.Fatal(err)
	}
	switched := signIn(t, victim)
	victim.Post(fmt.Sprintf("/orgs/%d/switch", second), nil)
	refused(victim, switched, ended)
	if n := len(linkedAccounts(t, client, second)); n != 0 {
		t.Fatalf("the other workspace got %d accounts", n)
	}
	victim.Post(fmt.Sprintf("/orgs/%d/switch", orgID), nil)

	cancelled, _, _ := strings.Cut(signIn(t, victim), "?")
	refused(victim, cancelled+"?error=access_denied", ended)
	address := signIn(t, victim)
	_, state, _ := strings.Cut(address, "state=")
	refused(victim, githubCallback+"?error=access_denied&state="+state, "GitHub wasn't connected.")

	if github.exchanges != 0 {
		t.Errorf("sent %d codes to GitHub that weren't ours to send", github.exchanges)
	}
	works := signIn(t, victim)
	victim.Get(works).AssertRedirect(appsPage)
	victim.Get(works).AssertRedirect(appsPage).AssertFlash("error", ended)
	if github.exchanges != 1 {
		t.Errorf("%d exchanges, want 1", github.exchanges)
	}
}

func TestGitHubRefusesTheCode(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	newFakeGitHub(t, client).refuse = true
	browser := client.NewBrowser().ActingAs(&owner)
	browser.Get(signIn(t, browser)).AssertRedirect(appsPage).AssertFlash("error", "GitHub couldn't confirm the sign-in. Try again.")
	if n := len(linkedAccounts(t, client, orgID)); n != 0 {
		t.Errorf("linked %d accounts", n)
	}
}

func TestWhoSeesAndEndsLinkedAccounts(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	newFakeGitHub(t, client)
	browser := client.NewBrowser().ActingAs(&owner)
	browser.Get(signIn(t, browser))
	id := linkedAccounts(t, client, orgID)[0].ID
	address := fmt.Sprintf("%s/%d", appsPage, id)

	member := join(t, client, orgID, accounts.RoleMember)
	as := client.NewBrowser().ActingAs(&member)
	as.Get(appsPage).AssertProp("can_manage", false).AssertPropCount("others", 0).AssertProp("apps.0.account", nil).AssertDontSee("octocat")
	as.Post(appsPage+"/github", nil).AssertForbidden()
	as.PatchJSON(address, map[string]any{"key_ids": []int64{}}).AssertNotFound()
	as.Delete(address).AssertNotFound()

	admin := join(t, client, orgID, accounts.RoleAdmin)
	as = client.NewBrowser().ActingAs(&admin)
	as.Get(appsPage).AssertProp("others.0.owner_name", owner.Name).AssertProp("others.0.label", "octocat")
	as.Get("/tools/github/get-issue").AssertProp("provider.connected", false)
	as.PatchJSON(address, map[string]any{"key_ids": []int64{}}).AssertNotFound()
	for _, path := range []string{"/exa", "/nothing"} {
		as.Post(appsPage+path, nil).AssertNotFound()
	}
	as.Delete(address).AssertRedirect(appsPage)
	as.Get("/audit").AssertProp("events.0.action", "account.unlinked").AssertProp("events.0.owner_name", owner.Name)

	outsider, _ := tests.VerifiedUser(t, client)
	browser.Get(signIn(t, browser))
	again := fmt.Sprintf("%s/%d", appsPage, linkedAccounts(t, client, orgID)[0].ID)
	client.NewBrowser().ActingAs(&outsider).Delete(again).AssertNotFound()
}

func TestNobodyPastesAKeyForGitHub(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	client.ActingAs(&owner).Get("/tools").AssertProp("providers.github.uses_account", true)
	client.ActingAs(&owner).PostJSON("/tools/providers", map[string]any{"provider_id": "github", "key": "ghp_pasted"}).AssertInvalid("key")
	_, err := services.From(client.Context()).Accounts.PutProviderKey(client.Context(), orgID,
		accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, "github", []byte("ghp_pasted"))
	if !errors.Is(err, accounts.ErrProviderNotAllowed) {
		t.Errorf("saved a pasted key: %v", err)
	}
}
