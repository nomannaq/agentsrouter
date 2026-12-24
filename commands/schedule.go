package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/jobs"
)

func Schedule(_ context.Context, s *schedule.Schedule) {
	s.Job(jobs.ExpireInvitations{}).Hourly()
	s.Job(jobs.ExpireReservations{}).EveryMinute()
	s.Job(jobs.PruneOAuth{}).Hourly()
	s.Job(jobs.PruneRefusedKeyUses{}).Hourly()
}
