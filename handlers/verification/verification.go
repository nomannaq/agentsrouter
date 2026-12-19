// Package verification confirms that people own their email address.
package verification

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/handlers/invitations"
	"app/models"
)

// Show asks the user to check their inbox.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.HasVerifiedEmail() {
		return redirectAfterAuth(r)
	}

	return inertia.Render("auth/VerifyEmail", inertia.Props{"email": user.Email})
}

// Store sends a new link.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.HasVerifiedEmail() {
		return auth.RedirectIntendedRoute("dashboard")
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "We've sent you a new verification link.")

	return web.Back()
}

// Update handles the link in the email.
func Update(r *web.Request) *web.Response {
	_, err := auth.VerifyEmail[models.User](r)
	if errors.Is(err, urls.ErrExpired) || errors.Is(err, urls.ErrInvalidSignature) ||
		errors.Is(err, auth.ErrInvalidVerificationLink) {
		inertia.Flash(r, "status", "That link has expired or is invalid. Please request a new one.")

		return web.RedirectRoute("verification.notice")
	}
	if err != nil {
		return web.Fail(err)
	}

	return redirectAfterAuth(r)
}

func redirectAfterAuth(r *web.Request) *web.Response {
	if path, ok := invitations.PullReturn(r); ok {
		return web.Redirect(path)
	}

	return auth.RedirectIntendedRoute("dashboard")
}
