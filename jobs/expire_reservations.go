package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/services"
)

// ExpireReservations counts the budget reservations of calls that never
// reported back. A second run finds nothing left to expire.
type ExpireReservations struct{}

// JobOptions keeps sweeps from piling up while the worker is down. The lock ends
// on its own, because a lost job would otherwise hold it and stop every later sweep.
func (ExpireReservations) JobOptions() queue.Options {
	return queue.Options{UniqueFor: 5 * time.Minute}
}

func (ExpireReservations) Handle(ctx context.Context) error {
	_, err := services.From(ctx).Billing.ExpireReservations(ctx)

	return err
}
