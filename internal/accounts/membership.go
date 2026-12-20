package accounts

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// OrgIDs returns the user's orgs, oldest membership first.
// A user with none gets an empty slice.
func (s *Service) OrgIDs(ctx context.Context, userID int64) ([]int64, error) {
	ids, err := db.Select[int64](ctx, "select user_org_ids(?)", userID)
	if err != nil {
		return nil, fmt.Errorf("accounts: org ids: %w", err)
	}

	return ids, nil
}

// Role returns the user's role in orgID.
// A missing membership or a soft-deleted org is ErrNotMember.
func (s *Service) Role(ctx context.Context, orgID, userID int64) (Role, error) {
	var role Role
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		raw, err := db.SelectOne[string](ctx, `
			select memberships.role
			from memberships
			join orgs on orgs.id = memberships.org_id
			where memberships.user_id = ? and memberships.org_id = ? and orgs.deleted_at is null`, userID, orgID)
		if db.IsNotFound(err) {
			return ErrNotMember
		}
		if err != nil {
			return err
		}
		role, err = ParseRole(raw)

		return err
	})
	if err != nil {
		return "", fmt.Errorf("accounts: role: %w", err)
	}

	return role, nil
}
