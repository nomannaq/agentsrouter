// Package policies decides what the signed-in member may do.
package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/models"
)

// ConnectApps is allowing an app to use a workspace, where the person has role.
// The page is outside orgs.Member, because the person picks the workspace on it.
func ConnectApps(role accounts.Role) auth.Ability[models.User] {
	return func(context.Context, *models.User) error {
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

// ManageKeys is creating and revoking API keys.
// The role is the one orgs.Member stored on the request.
func ManageKeys() auth.Ability[models.User] {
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
