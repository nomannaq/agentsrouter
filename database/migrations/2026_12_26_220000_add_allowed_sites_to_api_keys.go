package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addAllowedSitesToApiKeys lets people limit the sites that a key or connected
// app may send data to. Null means every site, so existing keys keep working.
// It also adds the outcome for a call that was refused for its site.
func addAllowedSitesToApiKeys(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		// "not valid" skips the check of every old row, while calls would have to
		// wait. They passed the old rules, which differ only for the new outcome.
		`alter table calls
			drop constraint calls_outcome_check,
			drop constraint calls_refused_check,
			add constraint calls_outcome_check check (outcome in
				('completed', 'timeout', 'canceled', 'unreachable', 'too_large', 'undecodable',
				'no_provider_key', 'over_budget', 'not_allowed', 'site_not_allowed', 'secret_in_input')) not valid,
			add constraint calls_refused_check check (outcome not in
				('no_provider_key', 'over_budget', 'not_allowed', 'site_not_allowed', 'secret_in_input')
				or (provider_status is null and actual_charge_micro is null and counted_micro is not null and counted_micro = 0)) not valid`,
		// After calls, as recording a call does it. The other order can deadlock.
		`alter table api_keys
			add column allowed_sites text[],
			add constraint api_keys_allowed_sites_check check (cardinality(allowed_sites) between 1 and 50)`,
		`alter table audit_events
			drop constraint audit_events_action_check,
			drop constraint audit_events_list_check,
			add constraint audit_events_action_check check (action in (
				'org.created', 'org.renamed', 'key.created', 'key.revoked', 'key.disabled', 'key.enabled',
				'key.tools_changed', 'key.addresses_changed', 'key.sites_changed', 'key.sending_out_allowed',
				'app.connected', 'app.disconnected',
				'invitation.sent', 'invitation.revoked', 'invitation.accepted', 'invitation.declined',
				'member.role_changed', 'member.removed', 'member.left',
				'provider_key.created', 'provider_key.replaced', 'provider_key.disabled',
				'provider_key.enabled', 'provider_key.deleted',
				'budget.set', 'budget.removed',
				'account.linked', 'account.unlinked',
				'secret_removal.enabled', 'secret_removal.disabled',
				'secret_refusal.enabled', 'secret_refusal.disabled',
				'injection_warning.enabled', 'injection_warning.disabled'
			)),
			add constraint audit_events_list_check check (action in ('key.tools_changed', 'key.addresses_changed', 'key.sites_changed')
				or (old_list is null and new_list is null))`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
