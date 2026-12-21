package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCallsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "calls", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		table.ForeignID("api_key_id").Nullable().Constrained().NullOnDelete()
		table.Text("provider_id")
		table.Text("tool_id")
		table.Text("credential_source")
		table.ForeignID("provider_key_id").Nullable().Constrained().NullOnDelete()
		table.BigInteger("credential_revision").Nullable()
		table.Text("outcome")
		table.Integer("provider_status").Nullable()
		table.Integer("duration_ms")
		table.Text("currency")
		table.JSONB("price_lines")
		table.Text("pricing_verified_at")
		table.BigInteger("max_charge_micro")
		table.BigInteger("actual_charge_micro").Nullable()
		table.Boolean("guard_scanned").Default(false)
		table.Text("guard_action")
		table.Float("guard_score").Precision(24).Nullable()
		table.Timestamp("created_at")

		table.Index("org_id", "created_at", "id")
		table.Index("provider_key_id")
		table.Index("api_key_id")
		table.Check("calls_credential_source_check", "credential_source in ('own', 'ours')")
		table.Check("calls_outcome_check", "outcome in ('completed', 'timeout', 'canceled', 'unreachable', 'too_large', 'undecodable')")
		table.Check("calls_provider_status_check", "outcome <> 'completed' or provider_status is not null")
		table.Check("calls_duration_ms_check", "duration_ms >= 0")
		table.Check("calls_currency_check", "currency in ('USD', 'EUR')")
		table.Check("calls_max_charge_micro_check", "max_charge_micro >= 0")
		table.Check("calls_actual_charge_micro_check", "actual_charge_micro is null or actual_charge_micro between 0 and max_charge_micro")
		table.Check("calls_guard_action_check", "guard_action in ('pass', 'annotate', 'redact', 'block')")
		table.Check("calls_guard_scanned_check", "guard_scanned or (guard_action = 'pass' and guard_score is null)")
	}); err != nil {
		return err
	}

	statements := []string{
		"alter table calls enable row level security",
		"create policy calls_isolation on calls for all using (org_id = nullif(current_setting('app.org_id', true), '')::bigint) with check (org_id = nullif(current_setting('app.org_id', true), '')::bigint)",
		"revoke update, delete, truncate on calls from app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
