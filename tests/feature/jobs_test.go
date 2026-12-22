package feature_test

import (
	"testing"

	"go.laravel.com/queue"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/tests"
)

// The schedule dispatches a sweep every minute, also while no worker takes them.
func TestBudgetSweepsDoNotPileUp(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	for range 3 {
		if _, err := queue.Dispatch(client.Context(), jobs.ExpireReservations{}); err != nil {
			t.Fatal(err)
		}
	}
	queued.AssertPushedTimes[jobs.ExpireReservations](1)

	// A lost job must not stop later sweeps for good.
	if options := (jobs.ExpireReservations{}).JobOptions(); options.Unique || options.UniqueFor <= 0 {
		t.Errorf("the sweep's lock never ends: %+v", options)
	}
}
