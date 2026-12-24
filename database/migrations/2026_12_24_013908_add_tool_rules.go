package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addToolRules lets people limit the tools of a key or connected app. Null
// categories mean every tool, so existing keys keep all of them. A key that may
// read someone's linked account can't send data out until that person allows it.
//
// The database doesn't check the category names: one it doesn't know matches no
// tool, and a new category would need a migration each time.
func addToolRules(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		`alter table api_keys
			add column tool_categories text[],
			add constraint api_keys_tool_categories_check check (cardinality(tool_categories) > 0)`,
		"alter table linked_account_keys add column may_send_out boolean not null default false",
		`alter table calls
			drop constraint calls_outcome_check,
			drop constraint calls_refused_check,
			add constraint calls_outcome_check check (outcome in
				('completed', 'timeout', 'canceled', 'unreachable', 'too_large', 'undecodable',
				'no_provider_key', 'over_budget', 'not_allowed')),
			add constraint calls_refused_check check (outcome not in ('no_provider_key', 'over_budget', 'not_allowed')
				or (provider_status is null and actual_charge_micro is null and counted_micro is not null and counted_micro = 0))`,
		`alter table audit_events
			drop constraint audit_events_action_check,
			add constraint audit_events_action_check check (action in (
				'org.created', 'org.renamed', 'key.created', 'key.revoked',
				'key.tools_changed', 'key.sending_out_allowed',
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
