package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/models"
)

// ManageSecurity is choosing how tool results are checked.
// The role is the one orgs.Member stored on the request.
func ManageSecurity() auth.Ability[models.User] {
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
