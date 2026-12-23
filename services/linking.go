package services

import (
	"context"
	"errors"
	"fmt"

	"app/internal/accounts"
	"app/internal/linking"
)

// refreshAccess adapts an app's sign-in to what accounts needs to refresh tokens.
func refreshAccess(l *linking.Service) accounts.RefreshAccess {
	return func(ctx context.Context, providerID string, refresh []byte) (accounts.AccountTokens, error) {
		tokens, err := l.Refresh(ctx, providerID, refresh)
		if errors.Is(err, linking.ErrRefused) {
			return accounts.AccountTokens{}, fmt.Errorf("%w: %w", accounts.ErrAccessRefused, err)
		}
		return accounts.AccountTokens(tokens), err
	}
}
