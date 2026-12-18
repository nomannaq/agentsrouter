package accounts

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// inOrg runs fn in a transaction with app.org_id set to orgID.
//
// The previous value is set back when fn succeeds. A value set inside a
// released savepoint stays set for the rest of the outer transaction, so the
// caller would otherwise see the other org's rows. When fn returns an error,
// rolling the savepoint back restores the setting on its own.
func inOrg(ctx context.Context, orgID int64, fn func(ctx context.Context) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		previous, err := currentOrgID(ctx)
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

// currentOrgID reads app.org_id. It is NULL when never set, and an empty
// string after an earlier transaction on the same connection; both become
// an empty string.
func currentOrgID(ctx context.Context) (string, error) {
	var row struct {
		Value *string `db:"value"`
	}
	if err := db.SelectOneInto(ctx, &row, "select current_setting('app.org_id', true) as value"); err != nil {
		return "", err
	}
	if row.Value == nil {
		return "", nil
	}

	return *row.Value, nil
}

func setOrgID(ctx context.Context, orgID string) error {
	_, err := db.SelectOne[string](ctx, "select set_config('app.org_id', ?, true)", orgID)

	return err
}

// CreatePersonalOrg creates an org named name and an owner membership for userID.
func (s *Service) CreatePersonalOrg(ctx context.Context, userID int64, name string) (int64, error) {
	// The isolation policy checks id on insert, so the id is taken before the row exists.
	id, err := db.SelectOne[int64](ctx, "select nextval(pg_get_serial_sequence('orgs', 'id'))")
	if err != nil {
		return 0, fmt.Errorf("accounts: create personal org: %w", err)
	}

	err = inOrg(ctx, id, func(ctx context.Context) error {
		now := date.Now(ctx)
		if err := db.Table("orgs").Insert(ctx, db.Values{
			"id":         id,
			"name":       name,
			"created_at": now,
			"updated_at": now,
		}); err != nil {
			return err
		}

		return db.Table("memberships").Insert(ctx, db.Values{
			"org_id":     id,
			"user_id":    userID,
			"role":       string(RoleOwner),
			"created_at": now,
			"updated_at": now,
		})
	})
	if err != nil {
		return 0, fmt.Errorf("accounts: create personal org: %w", err)
	}

	return id, nil
}
