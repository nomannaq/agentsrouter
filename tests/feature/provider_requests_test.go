package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/internal/accounts"
	"app/tests"
)

func TestMemberCanRequestProvider(t *testing.T) {
	client := tests.New(t)
	_, orgID := tests.VerifiedUser(t, client)
	member := client.Create(factories.User)
	joinOrg(t, client.Context(), orgID, member.ID, accounts.RoleMember)
	client = client.ActingAs(&member).WithoutRedirects()

	// The button is on both tabs, and people stay where they were.
	client.From("/tools").Post("/provider-requests", url.Values{
		"provider_name": {"  Example provider  "},
		"use_case":      {"  Research  "},
	}).AssertRedirect("/tools")
	client.Get("/tools").AssertInertia("Tools").
		AssertFlash("status", "Request sent. Thanks for telling us.")

	tests.InOrg(t, client.Context(), orgID)
	client.AssertDatabaseHas("provider_requests", db.Values{
		"org_id": orgID, "user_id": member.ID, "provider_name": "Example provider", "use_case": "Research",
	})
}

func TestProviderRequestRequiresValidName(t *testing.T) {
	for _, tc := range []struct {
		name string
		form url.Values
	}{
		{name: "missing", form: url.Values{}},
		{name: "too long", form: url.Values{"provider_name": {strings.Repeat("界", 101)}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user, orgID := tests.VerifiedUser(t, client)
			client.ActingAs(&user).From("/tools/providers").WithoutRedirects().
				Post("/provider-requests", tc.form).AssertRedirectBack().AssertInvalid("provider_name")

			tests.InOrg(t, client.Context(), orgID)
			client.AssertDatabaseEmpty("provider_requests")
		})
	}
}

func TestGuestCannotRequestProvider(t *testing.T) {
	client := tests.New(t)
	client.WithoutRedirects().Post("/provider-requests", url.Values{
		"provider_name": {"Example provider"},
	}).AssertRedirectToRoute("login")
}
