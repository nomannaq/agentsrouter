package jobs

import (
	"context"

	"app/services"
)

// PruneRefusedKeyUses deletes the networks of refused key uses after 90 days. A
// second run finds nothing left to delete.
type PruneRefusedKeyUses struct{}

func (PruneRefusedKeyUses) Handle(ctx context.Context) error {
	return services.From(ctx).Accounts.PruneRefusedKeyUses(ctx)
}
