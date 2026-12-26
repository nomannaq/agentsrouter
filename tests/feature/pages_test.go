package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestPublicPagesRender(t *testing.T) {
	client := tests.New(t)

	for path, component := range map[string]string{
		"/login":           "auth/Login",
		"/register":        "auth/Register",
		"/forgot-password": "auth/ForgotPassword",
	} {
		client.Get(path).AssertOK().AssertInertia(component)
	}
}

func TestTheRootGoesToLogin(t *testing.T) {
	tests.New(t).Get("/").AssertRedirect("/login")
}

func TestDashboardPages(t *testing.T) {
	client := tests.New(t)
	verified, _ := tests.VerifiedUser(t, client)
	unverified := client.Create(factories.User.State(factories.Unverified))

	for path, component := range map[string]string{
		"/home":             "Home",
		"/playground":       "Playground",
		"/tools":            "Tools",
		"/tools/exa/search": "Tool",
		"/tools/apps":       "Apps",
		"/keys/agents":      "Agents",
		"/activity":         "Activity",
		"/security":         "Security",
		"/keys":             "Keys",
		"/members":          "Members",
		"/audit":            "Audit",
		"/billing":          "Billing",
		"/settings":         "Settings",
	} {
		client.Get(path).AssertRedirect("/login")
		client.ActingAs(&unverified).Get(path).AssertRedirect("/email/verify")
		client.ActingAs(&verified).Get(path).AssertOK().AssertInertia(component)
	}
}

func TestOldAddressesStillWork(t *testing.T) {
	client := tests.New(t)
	user, _ := tests.VerifiedUser(t, client)
	client = client.ActingAs(&user)
	client.Get("/overview").AssertRedirect("/home")
	client.Get("/connections").AssertRedirect("/keys/agents")
	client.Get("/tools/providers").AssertRedirect("/tools")
}
