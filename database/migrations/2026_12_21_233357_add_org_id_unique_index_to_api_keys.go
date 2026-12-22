package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addOrgIdUniqueIndexToApiKeys lets other tables refer to a key together with
// its org, so a row can't point at another org's key.
//
// It is not built .Online(): in Laravel Go v0.4.0 that waits forever for the
// transaction in which migrate holds its own lock. api_keys is small, so writes
// wait only a moment.
func addOrgIdUniqueIndexToApiKeys(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		"create unique index api_keys_org_id_id_unique on api_keys (org_id, id)",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
