package accounts

import (
	"context"
	"fmt"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// RequestProvider records a member's request for a provider.
func (s *Service) RequestProvider(ctx context.Context, orgID int64, actor Actor, providerName, useCase string) error {
	if !actor.Role.atLeast(RoleMember) {
		return fmt.Errorf("accounts: request provider: %w", ErrNotMember)
	}
	if nameLength := utf8.RuneCountInString(providerName); nameLength < 1 || nameLength > 100 || utf8.RuneCountInString(useCase) > 1000 {
		return fmt.Errorf("accounts: request provider: %w", ErrInvalidProviderRequest)
	}

	if err := inOrg(ctx, orgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, `
			insert into provider_requests (org_id, user_id, provider_name, use_case, created_at)
			values (?, ?, ?, ?, ?)`, orgID, actor.UserID, providerName, useCase, date.Now(ctx))
		return err
	}); err != nil {
		return fmt.Errorf("accounts: request provider: %w", err)
	}

	return nil
}
