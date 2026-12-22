package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createReservationsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "reservations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		table.BigInteger("api_key_id").Nullable()
		table.Text("idempotency_key")
		table.Text("currency")
		table.Date("period_start")
		table.BigInteger("max_charge_micro")
		table.BigInteger("actual_charge_micro").Nullable()
		table.Text("state")
		table.Timestamp("expires_at")
		table.Timestamp("created_at")
		table.Timestamp("settled_at").Nullable()
		table.Timestamp("released_at").Nullable()

		table.Unique("org_id", "idempotency_key")
		table.Foreign("org_id", "api_key_id").References("api_keys", "org_id", "id").CascadeOnDelete()
		table.Check("reservations_currency_check", "currency in ('USD', 'EUR')")
		table.Check("reservations_max_charge_micro_check", "max_charge_micro >= 0")
		table.Check("reservations_state_check", "state in ('reserved', 'settled', 'released', 'expired')")
		// An expired reservation is settled at its maximum: we never learned the real charge.
		table.Check("reservations_settled_check", "(state in ('settled', 'expired')) = (settled_at is not null and actual_charge_micro is not null)")
		table.Check("reservations_unsettled_check", "state in ('settled', 'expired') or (settled_at is null and actual_charge_micro is null)")
		table.Check("reservations_released_check", "(state = 'released') = (released_at is not null)")
		table.Check("reservations_actual_charge_micro_check", "actual_charge_micro is null or actual_charge_micro between 0 and max_charge_micro")
	}); err != nil {
		return err
	}

	statements := []string{
		"create index reservations_due_index on reservations (expires_at) where state = 'reserved'",
		"alter table reservations enable row level security",
		"create policy reservations_isolation on reservations for all using (org_id = nullif(current_setting('app.org_id', true), '')::bigint) with check (org_id = nullif(current_setting('app.org_id', true), '')::bigint)",
		"revoke delete, truncate on reservations from app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
