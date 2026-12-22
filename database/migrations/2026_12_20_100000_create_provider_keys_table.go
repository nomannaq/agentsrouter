package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createProviderKeysTable(ctx context.Context) error {
	if err := schema.Create(ctx, "provider_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		table.Text("provider_id")
		table.Binary("kid")
		table.Binary("ciphertext")
		table.SmallInteger("key_version")
		table.BigInteger("credential_revision").Default(1)
		table.Text("hint").Default("")
		table.Text("state")
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("created_at")
		table.Timestamp("updated_at")
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("verified_at").Nullable()

		table.Unique("org_id", "provider_id")
		table.Check("provider_keys_kid_check", "octet_length(kid) = 16")
		table.Check("provider_keys_key_version_check", "key_version >= 1")
		table.Check("provider_keys_credential_revision_check", "credential_revision >= 1")
		table.Check("provider_keys_state_check", "state in ('unverified', 'active', 'invalid', 'disabled')")
		table.Check("provider_keys_verified_at_check", "state <> 'active' or verified_at is not null")
	}); err != nil {
		return err
	}

	statements := []string{
		"alter table provider_keys enable row level security",
		"create policy provider_keys_isolation on provider_keys for all using (org_id = nullif(current_setting('app.org_id', true), '')::bigint) with check (org_id = nullif(current_setting('app.org_id', true), '')::bigint)",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
