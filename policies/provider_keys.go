package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/models"
)

// ManageProviderKeys allows owners and admins to manage provider keys.
func ManageProviderKeys() auth.Ability[models.User] {
	return func(ctx context.Context, _ *models.User) error {
		_, role := orgs.Current(ctx)
		switch role {
		case accounts.RoleOwner, accounts.RoleAdmin:
			return auth.Allow(true)
		case accounts.RoleMember:
			return auth.Allow(false)
		default:
			return auth.Allow(false)
		}
	}
}
