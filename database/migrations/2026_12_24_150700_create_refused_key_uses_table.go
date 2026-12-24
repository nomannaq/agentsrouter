package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createRefusedKeyUsesTable remembers from where a key was refused because its
// list doesn't have that address. One row per key and network, so that someone
// who keeps trying can't fill it. IP addresses are personal data, so they go
// after 90 days.
func createRefusedKeyUsesTable(ctx context.Context) error {
	// The foreign key locks api_keys, which every call reads and writes.
	if _, err := db.Exec(ctx, "set local lock_timeout = '2s'"); err != nil {
		return err
	}
	if err := schema.Create(ctx, "refused_key_uses", func(table *schema.Blueprint) {
		table.BigInteger("org_id")
		table.BigInteger("api_key_id")
		table.Text("network")
		table.TimestampTZ("first_seen_at")
		table.TimestampTZ("last_seen_at")

		table.Primary("org_id", "api_key_id", "network")
		table.Foreign("org_id", "api_key_id").References("api_keys", "org_id", "id").CascadeOnDelete()
	}); err != nil {
		return err
	}
	if err := isolateByOrg(ctx, "refused_key_uses"); err != nil {
		return err
	}

	for _, statement := range []string{
		`create function prune_refused_key_uses() returns void
language sql volatile security definer
set search_path = pg_catalog, public
as $$ delete from refused_key_uses where last_seen_at < now() - interval '90 days' $$`,
		"revoke execute on function prune_refused_key_uses() from public",
		"grant execute on function prune_refused_key_uses() to app",
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
