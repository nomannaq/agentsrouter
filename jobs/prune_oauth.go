package jobs

import (
	"context"

	"app/services"
)

// PruneOAuth deletes OAuth tokens that ended long ago. A second run finds
// nothing left to delete.
type PruneOAuth struct{}

func (PruneOAuth) Handle(ctx context.Context) error {
	return services.From(ctx).Accounts.PruneOAuth(ctx)
}
