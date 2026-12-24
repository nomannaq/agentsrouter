package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addAllowedAddressesToApiKeys lets people limit where an API key may be used
// from. Null means anywhere, so existing keys keep working. Apps can't have a
// list: everyone's Claude or ChatGPT calls from the same addresses.
func addAllowedAddressesToApiKeys(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		`alter table api_keys
			add column allowed_addresses text[],
			add constraint api_keys_allowed_addresses_check check (allowed_addresses is null
				or (kind = 'key' and cardinality(allowed_addresses) between 1 and 20))`,
		`alter table audit_events
			drop constraint audit_events_action_check,
			add constraint audit_events_action_check check (action in (
				'org.created', 'org.renamed', 'key.created', 'key.revoked',
				'key.tools_changed', 'key.addresses_changed', 'key.sending_out_allowed',
				'app.connected', 'app.disconnected',
				'invitation.sent', 'invitation.revoked', 'invitation.accepted', 'invitation.declined',
				'member.role_changed', 'member.removed', 'member.left',
				'provider_key.created', 'provider_key.replaced', 'provider_key.disabled',
				'provider_key.enabled', 'provider_key.deleted',
				'budget.set', 'budget.removed',
				'account.linked', 'account.unlinked'
			))`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
