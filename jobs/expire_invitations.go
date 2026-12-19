package jobs

import (
	"context"

	"app/services"
)

// ExpireInvitations marks pending invitations past their expiry as expired.
// A second run finds nothing left to expire.
type ExpireInvitations struct{}

func (ExpireInvitations) Handle(ctx context.Context) error {
	_, err := services.From(ctx).Accounts.ExpireInvitations(ctx)

	return err
}
