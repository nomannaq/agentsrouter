package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createApiKeysTable(ctx context.Context) error {
	if err := schema.Create(ctx, "api_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("display_prefix").Length(12)
		table.String("hash").Unique()
		table.SmallInteger("hash_version").Default(1)
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("created_at")
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("revoked_at").Nullable()

		table.Check("api_keys_hash_version_check", "hash_version >= 1")
		table.Index("org_id")
	}); err != nil {
		return err
	}

	statements := []string{
		"alter table api_keys enable row level security",
		"create policy api_keys_isolation on api_keys for all using (org_id = nullif(current_setting('app.org_id', true), '')::bigint) with check (org_id = nullif(current_setting('app.org_id', true), '')::bigint)",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
