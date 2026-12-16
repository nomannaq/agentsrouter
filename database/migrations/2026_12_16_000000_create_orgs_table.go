package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrgsTable(ctx context.Context) error {
	return schema.Create(ctx, "orgs", func(table *schema.Blueprint) {
		table.ID()
		table.Text("name")
		table.Text("region_policy").Default("eu")
		table.BigInteger("balance_micro").Default(0)
		table.BigInteger("reserved_micro").Default(0)
		table.BigInteger("floor_micro").Default(0)
		table.TimestampTZ("created_at").UseCurrent()

		table.Check("reserved_nonneg", "reserved_micro >= 0")
		table.Check("within_floor", "balance_micro - reserved_micro >= floor_micro")
	})
}
