package feature_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"app/tests"

	"go.laravel.com/db"
)

func TestPostgresRequiresAnOrganisationOwner(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	ctx := client.Context()
	newOrgID, err := db.SelectOne[int64](ctx, "select nextval(pg_get_serial_sequence('orgs', 'id'))")
	if err != nil {
		t.Fatal(err)
	}

	const checkMembership = "set constraints memberships_keep_org_owner immediate"
	const checkOrganisation = "set constraints orgs_require_owner immediate"
	for _, tc := range []struct {
		name       string
		statement  string
		args       []any
		scope      int64
		constraint string
	}{
		{
			name:       "remove the last owner",
			statement:  "delete from memberships where org_id = ? and user_id = ?",
			args:       []any{orgID, owner.ID},
			scope:      orgID,
			constraint: checkMembership,
		},
		{
			name:       "demote the last owner",
			statement:  "update memberships set role = 'member' where org_id = ? and user_id = ?",
			args:       []any{orgID, owner.ID},
			scope:      orgID,
			constraint: checkMembership,
		},
		{
			name:       "create an ownerless organisation",
			statement:  "insert into orgs (id, name, created_at, updated_at) values (?, 'Ownerless', now(), now())",
			args:       []any{newOrgID},
			scope:      newOrgID,
			constraint: checkOrganisation,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := db.Transaction(ctx, func(ctx context.Context) error {
				if _, err := db.Exec(ctx, "select set_config('app.org_id', ?, true)", strconv.FormatInt(tc.scope, 10)); err != nil {
					return err
				}
				if _, err := db.Exec(ctx, tc.statement, tc.args...); err != nil {
					return err
				}
				// The test runs inside a transaction. Force the deferred check in
				// this savepoint so we can assert the error without committing it.
				_, err := db.Exec(ctx, tc.constraint)
				return err
			})
			var violation interface{ SQLState() string }
			if !errors.As(err, &violation) || violation.SQLState() != "23514" || !strings.Contains(err.Error(), "An organisation needs at least one owner.") {
				t.Fatalf("expected an ownership constraint violation, got %v", err)
			}
		})
	}
}

func TestPostgresAllowsAnOrganisationOwnerHandoff(t *testing.T) {
	client := tests.New(t)
	owner, orgID := tests.VerifiedUser(t, client)
	successor, _ := tests.VerifiedUser(t, client)

	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "select set_config('app.org_id', ?, true)", strconv.FormatInt(orgID, 10)); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "delete from memberships where org_id = ? and user_id = ?", orgID, owner.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `insert into memberships (org_id, user_id, role, created_at, updated_at)
			values (?, ?, 'owner', now(), now())`, orgID, successor.ID); err != nil {
			return err
		}
		_, err := db.Exec(ctx, "set constraints orgs_require_owner, memberships_keep_org_owner immediate")
		return err
	})
	if err != nil {
		t.Fatalf("valid owner handoff: %v", err)
	}
}
