package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addAccountActionsToAuditEvents(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		`alter table audit_events
			drop constraint audit_events_action_check,
			drop constraint audit_events_provider_id_check,
			add constraint audit_events_action_check check (action in (
				'org.created', 'org.renamed', 'key.created', 'key.revoked',
				'app.connected', 'app.disconnected',
				'invitation.sent', 'invitation.revoked', 'invitation.accepted', 'invitation.declined',
				'member.role_changed', 'member.removed', 'member.left',
				'provider_key.created', 'provider_key.replaced', 'provider_key.disabled',
				'provider_key.enabled', 'provider_key.deleted',
				'budget.set', 'budget.removed',
				'account.linked', 'account.unlinked'
			)),
			add constraint audit_events_provider_id_check
				check (provider_id is null or action like 'provider_key.%' or action like 'account.%')`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
