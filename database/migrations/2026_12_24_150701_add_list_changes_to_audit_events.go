package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addListChangesToAuditEvents keeps a key's list of tools or addresses before
// and after a change. Null means no limit. Both are null for older events, which
// didn't keep it.
func addListChangesToAuditEvents(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		`alter table audit_events
			add column old_list text[],
			add column new_list text[],
			add constraint audit_events_list_check check (action in ('key.tools_changed', 'key.addresses_changed')
				or (old_list is null and new_list is null))`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
