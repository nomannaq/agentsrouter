package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/database/factories"
	"app/internal/accounts"
	"app/tests"
)

func TestAnOwnerSeesOnlyTheirOrgsKeys(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	other, otherOrg := tests.VerifiedUser(t, client)
	svc := tests.Accounts(t)

	if _, _, err := svc.CreateKey(client.Context(), orgID, owner.ID, "ci", nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.CreateKey(client.Context(), otherOrg, other.ID, "foreign-org-key", nil); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Get("/keys").AssertOK().AssertInertia("Keys").
		AssertProp("can_manage", true).
		AssertPropCount("keys", 1).
		AssertProp("keys.0.name", "ci").
		AssertProp("keys.0.created_by_name", owner.Name).
		AssertDontSee("foreign-org-key")
}

func TestAMemberCanViewKeysButNotChangeThem(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)

	secret, id, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}

	as := client.ActingAs(&member)
	as.Get("/keys").AssertOK().AssertInertia("Keys").
		AssertProp("can_manage", false).
		AssertProp("keys.0.name", "ci").
		AssertPropMissing("new_key")
	as.Post("/keys", url.Values{"name": {"nope"}}).AssertForbidden()
	as.Delete(fmt.Sprintf("/keys/%d", id)).AssertForbidden()

	if _, _, err := tests.Accounts(t).Authenticate(client.Context(), secret, ""); err != nil {
		t.Fatal(err)
	}
}

func TestAnAdminCanCreateAKey(t *testing.T) {
	client := tests.New(t)
	_, orgID := tests.VerifiedUser(t, client)
	admin := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, admin.ID, accounts.RoleAdmin)

	client.ActingAs(&admin).Post("/keys", url.Values{"name": {"ci"}}).AssertOK().
		AssertInertia("Keys").
		AssertProp("can_manage", true).
		AssertProp("new_key.name", "ci")
}

func TestCreatingAKeyShowsItOnce(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)

	created := client.ActingAs(&owner).Post("/keys", url.Values{"name": {"  ci  "}}).AssertOK().
		AssertInertia("Keys").
		AssertHeaderContains("Cache-Control", "no-store").
		AssertProp("new_key.name", "ci").
		AssertProp("keys.0.name", "ci").
		AssertPropMissing("keys.0.key").
		AssertPropMissing("keys.0.hash")

	secret := created.Prop[string]("new_key.key")
	prefix := created.Prop[string]("keys.0.display_prefix")
	if len(secret) != len("ar_live_")+26+7 || !strings.HasPrefix(secret, "ar_live_") || secret[:12] != prefix {
		t.Fatal("new key has an unexpected shape")
	}

	client.ActingAs(&owner).Get("/keys").AssertOK().AssertInertia("Keys").
		AssertPropMissing("new_key").
		AssertDontSee(secret)
}

func TestABlankKeyNameIsRejected(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	as := client.ActingAs(&owner)

	for _, name := range []string{"", "   "} {
		as.From("/keys").Post("/keys", url.Values{"name": {name}}).AssertRedirectBackWithErrors("name")
	}
}

func TestDeletingAKeyStopsItWorking(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	secret, id, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).From("/keys").Delete(fmt.Sprintf("/keys/%d", id)).
		AssertRedirect("/keys").
		AssertInertia("Keys").
		AssertFlash("status", "Key deleted.").
		AssertPropCount("keys", 0)

	if _, _, err := tests.Accounts(t).Authenticate(client.Context(), secret, ""); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("authenticate: %v", err)
	}
}

func TestAKeyCanBeDisabledAndEnabled(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	secret, id, err := tests.Accounts(t).CreateKey(client.Context(), orgID, owner.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	page := fmt.Sprintf("/keys/%d/enabled", id)
	off, on := url.Values{"enabled": {"false"}}, url.Values{"enabled": {"true"}}

	client.NewBrowser().ActingAs(&member).Patch(page, off).AssertForbidden()
	stranger, _ := tests.VerifiedUser(t, client)
	client.NewBrowser().ActingAs(&stranger).Patch(page, off).AssertNotFound()
	client.NewBrowser().WithToken(secret).GetJSON("/v1/key").AssertOK()

	as := client.NewBrowser().ActingAs(&owner)
	as.From("/keys").Patch(page, url.Values{}).AssertRedirectBackWithErrors("enabled")
	as.From("/keys").Patch(page, off).AssertRedirect("/keys").AssertFlash("status", "Key disabled.").
		AssertProp("keys.0.status", "disabled")
	client.NewBrowser().WithToken(secret).GetJSON("/v1/key").AssertUnauthorized()
	as.From("/keys").Patch(page, on).AssertRedirect("/keys").AssertFlash("status", "Key enabled.").
		AssertProp("keys.0.status", "active")
	client.NewBrowser().WithToken(secret).GetJSON("/v1/key").AssertOK()
}

func TestAKeyCanExpire(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	owner, _ := tests.VerifiedUser(t, client)
	as := client.ActingAs(&owner)
	at := func(d time.Duration) string { return date.Now(client.Context()).Add(d).UTC().Format(time.RFC3339) }

	// Only "never" means never, or a form without a date would make a key that lasts.
	for _, invalid := range []url.Values{
		{"expires": {"on"}},
		{"expires": {"on"}, "expires_at": {at(-time.Minute)}},
		{"expires": {"on"}, "expires_at": {"tomorrow"}},
		{"expires": {"never"}, "expires_at": {at(time.Hour)}},
		{"expires_at": {at(time.Hour)}},
	} {
		invalid.Set("name", "ci")
		as.From("/keys").Post("/keys", invalid).AssertRedirectBackWithErrors("expires_at")
	}
	as.Get("/keys").AssertPropCount("keys", 0)

	as.Post("/keys", url.Values{"name": {"lasting"}, "expires": {"never"}}).AssertOK().AssertProp("keys.0.expires_at", nil)
	id := as.Post("/keys", url.Values{"name": {"short"}, "expires": {"on"}, "expires_at": {at(time.Hour)}}).AssertOK().
		AssertProp("keys.0.status", "active").AssertProp("keys.0.expires_at", at(time.Hour)).
		Prop[int64]("new_key.id")

	client.Travel(time.Hour)
	as.Get("/keys").AssertProp("keys.0.status", "expired").AssertProp("keys.1.status", "active")
	as.From("/keys").Patch(fmt.Sprintf("/keys/%d/enabled", id), url.Values{"enabled": {"true"}}).
		AssertRedirect("/keys").AssertFlash("error", "This key has expired. Create a new one.")
}

func TestDeletingAnotherOrgsKeyIsNotFound(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)
	other, otherOrg := tests.VerifiedUser(t, client)
	secret, id, err := tests.Accounts(t).CreateKey(client.Context(), otherOrg, other.ID, "theirs", nil)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Delete(fmt.Sprintf("/keys/%d", id)).AssertNotFound()

	if _, _, err := tests.Accounts(t).Authenticate(client.Context(), secret, ""); err != nil {
		t.Fatal(err)
	}
}

func TestANonNumericKeyIDIsNotFound(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)

	client.ActingAs(&owner).Delete("/keys/nope").AssertNotFound()
}

func joinOrg(t *testing.T, ctx context.Context, orgID, userID int64, role accounts.Role) {
	t.Helper()

	tests.InOrg(t, ctx, orgID)
	if _, err := db.Exec(ctx, "insert into memberships (org_id, user_id, role, created_at, updated_at) values (?, ?, ?, now(), now())", orgID, userID, role); err != nil {
		t.Fatal(err)
	}
}
