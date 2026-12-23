package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addRefusalsToCalls lets calls hold the ones we refused before sending them.
// Such a call has no answer and costs nothing.
func addRefusalsToCalls(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		`alter table calls
			drop constraint calls_outcome_check,
			add constraint calls_outcome_check check (outcome in
				('completed', 'timeout', 'canceled', 'unreachable', 'too_large', 'undecodable', 'no_provider_key', 'over_budget')),
			add constraint calls_refused_check check (outcome not in ('no_provider_key', 'over_budget')
				or (provider_status is null and actual_charge_micro is null and counted_micro is not null and counted_micro = 0))`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
