package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createBudgetUsageTable adds one row per key, per workspace, per currency and
// per month. A new month is a new row, so nothing has to reset the counters.
func createBudgetUsageTable(ctx context.Context) error {
	if err := schema.Create(ctx, "budget_usage", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		// Null means the whole workspace.
		table.BigInteger("api_key_id").Nullable()
		table.Text("currency")
		table.Date("period_start")
		table.BigInteger("reserved_micro").Default(0)
		table.BigInteger("spent_micro").Default(0)

		table.Foreign("org_id", "api_key_id").References("api_keys", "org_id", "id").CascadeOnDelete()
		table.Check("budget_usage_currency_check", "currency in ('USD', 'EUR')")
		table.Check("budget_usage_period_start_check", "extract(day from period_start) = 1")
		table.Check("budget_usage_reserved_micro_check", "reserved_micro >= 0")
		table.Check("budget_usage_spent_micro_check", "spent_micro >= 0")
	}); err != nil {
		return err
	}

	statements := []string{
		"create unique index budget_usage_scope_unique on budget_usage (org_id, currency, period_start, api_key_id) nulls not distinct",
		// Every call updates two rows in place. Free space on the page keeps those
		// updates out of the indexes.
		"alter table budget_usage set (fillfactor = 50)",
		"alter table budget_usage enable row level security",
		"create policy budget_usage_isolation on budget_usage for all using (org_id = nullif(current_setting('app.org_id', true), '')::bigint) with check (org_id = nullif(current_setting('app.org_id', true), '')::bigint)",
		"revoke delete, truncate on budget_usage from app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
