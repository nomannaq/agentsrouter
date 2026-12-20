package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addProviderIDToAuditEvents(ctx context.Context) error {
	if _, err := db.Exec(ctx, "set local lock_timeout = '2s'"); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `
		alter table audit_events
			add column provider_id text,
			add constraint audit_events_provider_id_check
				check (provider_id is null or action like 'provider_key.%')`)
	return err
}
