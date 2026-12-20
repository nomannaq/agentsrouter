package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createMembershipsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "memberships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("role")
		table.Timestamps()

		table.Check("memberships_role_check", "role in ('owner', 'admin', 'member')")
		table.Unique("org_id", "user_id")
		table.Index("user_id")
	}); err != nil {
		return err
	}

	statements := []string{
		"alter table memberships enable row level security",
		"create policy memberships_isolation on memberships for all using (org_id = nullif(current_setting('app.org_id', true), '')::bigint) with check (org_id = nullif(current_setting('app.org_id', true), '')::bigint)",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
