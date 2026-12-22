// Package orgdb runs a domain's queries as one org. Row-level security hides
// every other org's rows from them.
package orgdb

import (
	"context"
	"strconv"

	"go.laravel.com/db"
)

// Transaction runs fn in a transaction with app.org_id set to orgID.
//
// The previous value is set back when fn succeeds. A value set inside a
// released savepoint stays set for the rest of the outer transaction, so the
// caller would otherwise see the other org's rows. When fn returns an error,
// rolling the savepoint back restores the setting on its own.
func Transaction(ctx context.Context, orgID int64, fn func(ctx context.Context) error) error {
	return TransactionWithAttempts(ctx, orgID, 1, fn)
}

// TransactionWithAttempts is Transaction, run again after a deadlock or a lock
// timeout, up to attempts times. fn must be safe to repeat. Inside another
// transaction it runs once, and the outermost one decides whether to retry.
func TransactionWithAttempts(ctx context.Context, orgID int64, attempts int, fn func(ctx context.Context) error) error {
	return db.TransactionWithAttempts(ctx, attempts, func(ctx context.Context) error {
		// Null when never set, and empty after an earlier transaction on the connection.
		previous, err := db.SelectOne[string](ctx, "select coalesce(current_setting('app.org_id', true), '')")
		if err != nil {
			return err
		}
		if err := setOrgID(ctx, strconv.FormatInt(orgID, 10)); err != nil {
			return err
		}
		if err := fn(ctx); err != nil {
			return err
		}

		return setOrgID(ctx, previous)
	})
}

func setOrgID(ctx context.Context, orgID string) error {
	_, err := db.SelectOne[string](ctx, "select set_config('app.org_id', ?, true)", orgID)

	return err
}
