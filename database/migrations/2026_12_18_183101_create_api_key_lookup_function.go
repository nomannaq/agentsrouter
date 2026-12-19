package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createApiKeyLookupFunction looks up an API key by its hash, before an org
// is known. It returns the key and org IDs only, and only for a key that is
// not revoked, not expired, and whose org is not deleted. The hash is unique,
// so there is at most one row.
func createApiKeyLookupFunction(ctx context.Context) error {
	statements := []string{
		`create function api_key_lookup(p_hash text) returns table (key_id bigint, org_id bigint)
language sql stable security definer
set search_path = pg_catalog, public
as $$ select api_keys.id, api_keys.org_id
from api_keys
join orgs on orgs.id = api_keys.org_id
where api_keys.hash = p_hash
  and api_keys.revoked_at is null
  and (api_keys.expires_at is null or api_keys.expires_at > now())
  and orgs.deleted_at is null $$`,
		"revoke execute on function api_key_lookup(text) from public",
		"grant execute on function api_key_lookup(text) to app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
