package jobs

import (
	"context"

	"app/services"
)

// ExpireReservations counts the budget reservations of calls that never
// reported back. A second run finds nothing left to expire.
type ExpireReservations struct{}

func (ExpireReservations) Handle(ctx context.Context) error {
	_, err := services.From(ctx).Billing.ExpireReservations(ctx)

	return err
}
