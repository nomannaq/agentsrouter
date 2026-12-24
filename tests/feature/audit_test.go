package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/database/factories"
	"app/internal/accounts"
	"app/services"
	"app/tests"
)

func TestAMemberCannotViewTheAuditLog(t *testing.T) {
	client := tests.New(t)
	_, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)

	client.ActingAs(&member).Get("/audit").AssertForbidden()
}

func TestAnOwnerSeesAnEventAfterCreatingAKey(t *testing.T) {
	client := tests.New(t)
	owner, _ := tests.VerifiedUser(t, client)

	client.ActingAs(&owner).Post("/keys", url.Values{"name": {"deploy"}}).AssertOK()
	client.ActingAs(&owner).Get("/audit").AssertOK().AssertInertia("Audit").
		AssertPropCount("events", 2).
		AssertProp("events.0.action", "key.created").
		AssertProp("events.0.actor_name", owner.Name).
		AssertProp("events.0.target_label", "deploy").
		AssertProp("events.1.action", "org.created")
}

func TestAuditShowsProviderNameAfterDeletingItsKey(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	actor := accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}
	svc := services.From(client.Context()).Accounts
	id, err := svc.PutProviderKey(client.Context(), orgID, actor, "exa", []byte(providerKeyFixture))
	if err != nil {
		t.Fatal(err)
	}

	client = client.ActingAs(&owner).WithoutRedirects()
	client.From("/tools").Delete(fmt.Sprintf("/tools/providers/%d", id)).AssertRedirectToRoute("tools")
	client.Get("/audit").AssertOK().AssertInertia("Audit").
		AssertProp("events.0.action", "provider_key.deleted").
		AssertProp("events.0.target_label", "Exa")
}
