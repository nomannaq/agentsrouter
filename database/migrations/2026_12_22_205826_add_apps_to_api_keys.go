package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addAppsToApiKeys lets a connected app be a row in api_keys, so budgets, calls
// and limits treat it like a key. An app signs in with OAuth tokens, so its row
// has no key: hash is null and display_prefix is empty.
func addAppsToApiKeys(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		"alter table api_keys alter column hash drop not null",
		`alter table api_keys
			add column kind text not null default 'key',
			add column oauth_client_id text,
			add constraint api_keys_kind_check check (kind in ('key', 'app')),
			add constraint api_keys_app_check check (case
				when kind = 'app' then hash is null and oauth_client_id is not null
				else hash is not null and oauth_client_id is null
			end),
			add constraint api_keys_oauth_client_id_check check (octet_length(oauth_client_id) <= 2000)`,
		// Connecting an app again reuses its row, and with it its budget.
		`create unique index api_keys_app_unique on api_keys (org_id, created_by, oauth_client_id)
			where kind = 'app' and revoked_at is null`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
