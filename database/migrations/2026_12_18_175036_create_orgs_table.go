package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createOrgsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "orgs", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Timestamps()
		table.SoftDeletes()
	}); err != nil {
		return err
	}

	statements := []string{
		"alter table orgs enable row level security",
		"create policy orgs_isolation on orgs for all using (id = nullif(current_setting('app.org_id', true), '')::bigint) with check (id = nullif(current_setting('app.org_id', true), '')::bigint)",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
