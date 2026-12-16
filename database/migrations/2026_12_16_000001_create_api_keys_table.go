package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAPIKeysTable(ctx context.Context) error {
	return schema.Create(ctx, "api_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained()
		table.Text("prefix").Unique()
		table.Binary("hash")
		table.Text("name")
		table.TimestampTZ("created_at").UseCurrent()
		table.TimestampTZ("revoked_at").Nullable()
	})
}
