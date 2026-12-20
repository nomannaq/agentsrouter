package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createProviderRequestsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "provider_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.Text("provider_name")
		table.Text("use_case").Default("")
		table.Timestamp("created_at")

		table.Index("org_id")
		table.Check("provider_requests_provider_name_check", "char_length(provider_name) between 1 and 100")
		table.Check("provider_requests_use_case_check", "char_length(use_case) <= 1000")
	}); err != nil {
		return err
	}

	statements := []string{
		"alter table provider_requests enable row level security",
		"create policy provider_requests_isolation on provider_requests for all using (org_id = nullif(current_setting('app.org_id', true), '')::bigint) with check (org_id = nullif(current_setting('app.org_id', true), '')::bigint)",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
