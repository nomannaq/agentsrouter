package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/models"
)

// ManageMembers is inviting people, changing roles, and removing members.
// An admin may not change an owner; that check stays in accounts.
// The role is the one orgs.Member stored on the request.
func ManageMembers() auth.Ability[models.User] {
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
