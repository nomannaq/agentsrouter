package accounts

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/orgdb"
)

// inOrg runs fn in a transaction that sees only orgID's rows.
func inOrg(ctx context.Context, orgID int64, fn func(ctx context.Context) error) error {
	return orgdb.Transaction(ctx, orgID, fn)
}

// CreateOrg creates an org named name, an owner membership for userID, and an org.created audit row.
func (s *Service) CreateOrg(ctx context.Context, userID int64, name string) (int64, error) {
	// The isolation policy checks id on insert, so the id is taken before the row exists.
	id, err := db.SelectOne[int64](ctx, "select nextval(pg_get_serial_sequence('orgs', 'id'))")
	if err != nil {
		return 0, fmt.Errorf("accounts: create org: %w", err)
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

		if err := db.Table("memberships").Insert(ctx, db.Values{
			"org_id":     id,
			"user_id":    userID,
			"role":       string(RoleOwner),
			"created_at": now,
			"updated_at": now,
		}); err != nil {
			return err
		}

		return record(ctx, id, &userID, AuditOrgCreated, id, "")
	})
	if err != nil {
		return 0, fmt.Errorf("accounts: create org: %w", err)
	}

	return id, nil
}

// RenameOrg sets the org's name. Only an owner may. The same name changes nothing and records nothing.
func (s *Service) RenameOrg(ctx context.Context, orgID int64, actor Actor, name string) error {
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		if !actor.Role.atLeast(RoleOwner) {
			return ErrRoleTooHigh
		}

		current, err := db.SelectOne[string](ctx, "select name from orgs where id = ? and deleted_at is null", orgID)
		if err != nil {
			return err
		}
		if current == name {
			return nil
		}

		if _, err := db.Exec(ctx, "update orgs set name = ?, updated_at = ? where id = ?", name, date.Now(ctx), orgID); err != nil {
			return err
		}

		return record(ctx, orgID, &actor.UserID, AuditOrgRenamed, orgID, "")
	})
	if err != nil {
		return fmt.Errorf("accounts: rename org: %w", err)
	}

	return nil
}
