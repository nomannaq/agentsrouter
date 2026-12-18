package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSignUpCreatesAnUnverifiedUserAndSendsALink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/register", url.Values{
		"name":                  {"Ada"},
		"email":                 {"Ada@Example.com"},
		"password":              {"correct horse"},
		"password_confirmation": {"correct horse"},
	}).AssertRedirect("/email/verify").AssertAuthenticated()

	user, err := model.Query[models.User]().WhereEq("email", "ada@example.com").First(client.Context())
	if err != nil {
		t.Fatalf("user not stored with a lowercase email: %v", err)
	}
	if user.Password == "correct horse" || user.HasVerifiedEmail() {
		t.Fatal("want a hashed password and an unverified email")
	}

	ids, err := tests.Accounts(t).OrgIDs(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1 {
		t.Fatalf("orgs = %v, want 1", ids)
	}
	tests.InOrg(t, client.Context(), ids[0])
	name, err := db.SelectOne[string](client.Context(), "select name from orgs where id = ?", ids[0])
	if err != nil {
		t.Fatal(err)
	}
	if name != "Ada" {
		t.Fatalf("org name = %q, want Ada", name)
	}

	// Unverified people can't reach the dashboard.
	client.Get("/overview").AssertRedirect("/email/verify")

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(link.RequestURI() + "x").AssertRedirect("/email/verify") // tampered
	client.Get(link.RequestURI()).AssertRedirect("/overview")
	client.Get("/overview").AssertOK().AssertInertia("Overview")
}

func TestSignUpRefusesBadInput(t *testing.T) {
	client := tests.New(t)
	taken := client.Create(factories.User)

	for name, form := range map[string]url.Values{
		"taken email":      {"name": {"A"}, "email": {taken.Email}, "password": {"correct horse"}, "password_confirmation": {"correct horse"}},
		"short password":   {"name": {"A"}, "email": {"a@example.com"}, "password": {"short"}, "password_confirmation": {"short"}},
		"wrong confirm":    {"name": {"A"}, "email": {"a@example.com"}, "password": {"correct horse"}, "password_confirmation": {"other horse"}},
		"not an email":     {"name": {"A"}, "email": {"nope"}, "password": {"correct horse"}, "password_confirmation": {"correct horse"}},
		"everything empty": {},
	} {
		t.Log(name)
		client.Post("/register", form).AssertGuest()
	}
}

func TestLoginAndLogout(t *testing.T) {
	client := tests.New(t)
	user, _ := tests.VerifiedUser(t, client)

	// Back to the page they wanted, after logging in.
	client.Get("/keys").AssertRedirect("/login")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertGuest()
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/keys").
		AssertAuthenticatedAs(&user)

	client.Get("/login").AssertRedirect("/overview")

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
	client.Get("/overview").AssertRedirect("/login")
}

func TestLoginIsThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}})
	}

	// Even the right password has to wait now.
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertGuest()
}

func TestPasswordReset(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, _ := tests.VerifiedUser(t, client)

	client.Post("/forgot-password", url.Values{"email": {"nobody@example.com"}})
	if n := len(emails.Queued[auth.ResetPasswordEmail]()); n != 0 {
		t.Fatalf("queued %d emails for an unknown address", n)
	}

	client.Post("/forgot-password", url.Values{"email": {user.Email}})
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	page := client.Get(link.RequestURI()).AssertOK().AssertInertia("auth/ResetPassword")
	page.AssertProp("email", user.Email)

	token := link.Path[len("/reset-password/"):]
	reset := func(token, password string) url.Values {
		return url.Values{"token": {token}, "email": {user.Email}, "password": {password}, "password_confirmation": {password}}
	}
	client.Post("/reset-password", reset("wrong-token", "first new password"))
	client.Post("/reset-password", reset(token, "second new password")).AssertRedirect("/login")
	client.Post("/reset-password", reset(token, "third new password")) // a link works once

	login := func(password string) url.Values {
		return url.Values{"email": {user.Email}, "password": {password}}
	}
	for _, password := range []string{"password", "first new password", "third new password"} {
		client.Post("/login", login(password)).AssertGuest()
	}
	client.Post("/login", login("second new password")).AssertAuthenticatedAs(&user)
}
