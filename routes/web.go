package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/activity"
	"app/handlers/agents"
	"app/handlers/apps"
	"app/handlers/audit"
	"app/handlers/authorizations"
	"app/handlers/budgets"
	"app/handlers/home"
	"app/handlers/invitations"
	"app/handlers/keyrules"
	"app/handlers/keys"
	"app/handlers/members"
	"app/handlers/onboarding"
	"app/handlers/orgs"
	"app/handlers/passwords"
	"app/handlers/providerrequests"
	"app/handlers/providers"
	"app/handlers/registrations"
	"app/handlers/security"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/tools"
	"app/handlers/verification"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/login") // logged-in users go on to the dashboard

	// Guests only
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login").WithHead(head.Head{Title: "Log in"})
		route.Post("/login", sessions.Store).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("login"))

		route.Get("/register", registrations.Create).Name("register").WithHead(head.Head{Title: "Sign up"})
		route.Post("/register", registrations.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("register"))

		route.Get("/forgot-password", passwords.Create).Name("password.request").
			WithHead(head.Head{Title: "Forgot password"})
		route.Post("/forgot-password", passwords.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-link"))
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset").
			WithHead(head.Head{Title: "Reset password"})
		route.Post("/reset-password", passwords.Update).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-reset"))
	})

	// Logged in
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/email/verify", verification.Show).Name("verification.notice").
			WithHead(head.Head{Title: "Verify your email"})
		route.Post("/email/verification-notification", verification.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verification.Update).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
	})

	// Public: a guest can see that an invitation exists. The web group already starts the session.
	route.Group(func(route *routing.Router) {
		route.Get("/invitations/{token}", invitations.Show).Name("invitations.show").
			WithHead(head.Head{Title: "Invitation"})
	})

	// Verified, with no current org needed: creating the first one, or answering an invitation.
	// Someone who already has an org may answer one too; the invitation's email is the check.
	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Get("/onboarding", onboarding.Show).Name("onboarding").
			WithHead(head.Head{Title: "Create your workspace"})
		route.Post("/onboarding", onboarding.Store).
			Middleware(middleware.ThrottlePerMinute(5).WithBucket("onboarding"))
		// Someone allows an app to use a workspace, which they pick on the page.
		// Each request reads the app's details from its own server, so it is limited.
		route.Get("/oauth/authorize", authorizations.Create).Name("oauth.authorize").
			WithHead(head.Head{Title: "Connect an agent"}).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("authorize"))
		route.Post("/oauth/authorize", authorizations.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("authorize-allow"))
		route.Post("/onboarding/invitations/{id}", onboarding.Join).Where("id", routing.Number).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("invitation-accept"))
		route.Post("/onboarding/invitations/{id}/decline", onboarding.Decline).Where("id", routing.Number).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("invitation-accept"))

		route.Post("/invitations/{token}", invitations.Update).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("invitation-accept"))
		route.Post("/invitations/{token}/decline", invitations.Decline).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("invitation-accept"))
		route.Post("/invitations/{token}/switch", invitations.Switch).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("invitation-switch"))
	})

	// The dashboard: logged in, with a verified email
	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}, orgs.Member{}, orgs.Shown{}).Group(func(route *routing.Router) {
		// Pages without data stay inline. A page moves to handlers/ when it has data.
		route.Get("/home", home.Index).Name("dashboard").WithHead(head.Head{Title: "Home"})
		route.Redirect("/overview", "/home") // Its address until 2026-12-24.
		// A placeholder that Home links to. It gets a place in the menu once it can do something.
		route.Get("/playground", func(*web.Request) *web.Response { return inertia.Render("Playground", nil) }).
			Name("playground").WithHead(head.Head{Title: "Playground"})
		// Optional onboarding steps after creating an org. Skipping them is fine:
		// the checklist on Home shows what is left.
		route.Get("/onboarding/invite", invitations.Onboarding).Name("onboarding.invite").
			WithHead(head.Head{Title: "Invite your team"})
		route.Post("/onboarding/invite", invitations.StoreOnboarding).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("invite"))
		route.Get("/onboarding/key", keys.Onboarding).Name("onboarding.key").
			WithHead(head.Head{Title: "Connect your first agent"})
		route.Post("/onboarding/key", keys.StoreOnboarding).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("create-key"))
		route.Get("/tools/{provider}/{tool}", tools.Show).Name("tools.show")
		route.Get("/tools/apps", apps.Index).Name("apps").WithHead(head.Head{Title: "Apps"})
		// Signing in at an app such as GitHub: Store goes there and Callback comes back.
		route.Post("/tools/apps/{provider}", apps.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("sign-in-to-app"))
		route.Get("/tools/apps/{provider}/callback", apps.Callback).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("sign-in-to-app-back"))
		route.Patch("/tools/apps/{id}", apps.Update).Where("id", routing.Number)
		route.Delete("/tools/apps/{id}", apps.Destroy).Where("id", routing.Number)
		route.Middleware(providers.NoStore{}).Group(func(route *routing.Router) {
			route.Get("/tools", tools.Index).Name("tools").WithHead(head.Head{Title: "Tools"})
			route.Redirect("/tools/providers", "/tools") // A page of its own until 2026-12-24.
			route.Post("/tools/providers", providers.Store).
				Middleware(middleware.ThrottlePerMinute(10).WithBucket("connect-provider"))
			route.Patch("/tools/providers/{id}", providers.Update).Where("id", routing.Number)
			route.Delete("/tools/providers/{id}", providers.Destroy).Where("id", routing.Number)
		})
		route.Post("/provider-requests", providerrequests.Store).
			Middleware(middleware.ThrottlePerMinute(5).WithBucket("request-provider"))
		route.Get("/activity", activity.Index).Name("activity").WithHead(head.Head{Title: "Activity"})
		route.Get("/security", security.Index).Name("security").WithHead(head.Head{Title: "Security"})
		route.Get("/keys", keys.Index).Name("keys").WithHead(head.Head{Title: "API keys"})
		route.Post("/keys", keys.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("create-key"))
		route.Patch("/keys/{id}", keys.Update).Where("id", routing.Number)
		route.Patch("/keys/{id}/enabled", keys.Switch).Where("id", routing.Number)
		route.Delete("/keys/{id}", keys.Destroy)
		route.Get("/keys/agents", agents.Index).Name("agents").WithHead(head.Head{Title: "Agents"})
		route.Delete("/keys/agents/{id}", agents.Destroy).Where("id", routing.Number)
		route.Redirect("/connections", "/keys/agents") // Its address until 2026-12-24.
		route.Patch("/keys/{id}/tools", keyrules.Update).Where("id", routing.Number)
		route.Patch("/keys/{id}/sites", keyrules.UpdateSites).Where("id", routing.Number)
		route.Get("/members", members.Index).Name("members").WithHead(head.Head{Title: "Members"})
		route.Patch("/members/{user}", members.Update).Where("user", routing.Number)
		route.Delete("/members/{user}", members.Destroy).Where("user", routing.Number)
		route.Post("/members/invitations", invitations.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("invite"))
		route.Delete("/members/invitations/{id}", invitations.Destroy).Where("id", routing.Number)
		route.Get("/audit", audit.Index).Name("audit").WithHead(head.Head{Title: "Audit log"})
		route.Patch("/org", orgs.Update)
		route.Get("/billing", budgets.Index).Name("billing").WithHead(head.Head{Title: "Billing"})
		route.Post("/billing/budgets", budgets.Store).
			Middleware(middleware.ThrottlePerMinute(20).WithBucket("set-budget"))
		route.Delete("/billing/budgets/{id}", budgets.Destroy).Where("id", routing.Number)
		route.Patch("/settings", settings.Update)
		route.Get("/settings", settings.Index).Name("settings").WithHead(head.Head{Title: "Settings"})
	})

	// Creating or switching a workspace doesn't depend on the one the page shows.
	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}, orgs.Member{}).Group(func(route *routing.Router) {
		route.Post("/orgs", orgs.Store).
			Middleware(middleware.ThrottlePerMinute(5).WithBucket("create-org"))
		route.Post("/orgs/{id}/switch", orgs.Switch).Where("id", routing.Number)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
