// Package providerrequests records requests for new providers.
package providerrequests

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/models"
	"app/services"
)

type storeRequest struct {
	ProviderName string  `json:"provider_name"`
	UseCase      *string `json:"use_case"`
}

func (f *storeRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProviderName, rule.Required, rule.Max(100)),
		rule.Field(&f.UseCase, rule.Max(1000)),
	)
}

// Store saves a request and returns to the page the form was on.
func Store(r *web.Request) *web.Response {
	// The dashboard middleware verifies membership, and any member can submit a request.
	form, err := r.Validate[storeRequest]()
	if err != nil {
		return web.Fail(err)
	}

	var useCase string
	if form.UseCase != nil {
		useCase = *form.UseCase
	}

	orgID, role := orgs.Current(r)
	actor := accounts.Actor{UserID: models.CurrentUser(r).ID, Role: role}
	if err := services.From(r).Accounts.RequestProvider(r, orgID, actor, form.ProviderName, useCase); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Request sent. Thanks for telling us.")
	return web.Back()
}
