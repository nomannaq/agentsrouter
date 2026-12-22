package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createBudgetsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "budgets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		// Null means the whole workspace.
		table.BigInteger("api_key_id").Nullable()
		table.Text("currency")
		table.BigInteger("limit_micro")
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("created_at")
		table.Timestamp("updated_at")

		table.Foreign("org_id", "api_key_id").References("api_keys", "org_id", "id").CascadeOnDelete()
		table.Check("budgets_currency_check", "currency in ('USD', 'EUR')")
		table.Check("budgets_limit_micro_check", "limit_micro >= 0")
	}); err != nil {
		return err
	}

	statements := []string{
		// Without "nulls not distinct" a workspace could have two budgets in one currency.
		"create unique index budgets_scope_unique on budgets (org_id, currency, api_key_id) nulls not distinct",
		"alter table budgets enable row level security",
		"create policy budgets_isolation on budgets for all using (org_id = nullif(current_setting('app.org_id', true), '')::bigint) with check (org_id = nullif(current_setting('app.org_id', true), '')::bigint)",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
