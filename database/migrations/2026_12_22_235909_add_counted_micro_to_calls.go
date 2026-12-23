package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addCountedMicroToCalls stores what each call counted against budgets. Without
// it, a call with no known price may have counted its maximum or nothing. It is
// null for calls recorded before this column.
func addCountedMicroToCalls(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		`alter table calls
			add column counted_micro bigint,
			add constraint calls_counted_micro_check check (counted_micro between 0 and max_charge_micro)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
