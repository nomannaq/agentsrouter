package migrations

import (
	"context"

	"go.laravel.com/db"
)

// refuseSecretsInInputs adds the outcome for a call that wasn't sent because an
// input holds a secret, the switch for it, and which findings are from an input.
func refuseSecretsInInputs(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		"alter table org_guard_settings add column refuse_secrets boolean not null default true",
		`alter table audit_events
			drop constraint audit_events_action_check,
			add constraint audit_events_action_check check (action in (
				'org.created', 'org.renamed', 'key.created', 'key.revoked', 'key.disabled', 'key.enabled',
				'key.tools_changed', 'key.addresses_changed', 'key.sending_out_allowed',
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
			))`,
		// "not valid" skips the check of every old row, while calls would have to
		// wait. They passed the old rules, which differ only for the new outcome.
		`alter table calls
			drop constraint calls_outcome_check,
			drop constraint calls_refused_check,
			add constraint calls_outcome_check check (outcome in
				('completed', 'timeout', 'canceled', 'unreachable', 'too_large', 'undecodable',
				'no_provider_key', 'over_budget', 'not_allowed', 'secret_in_input')) not valid,
			add constraint calls_refused_check check (outcome not in ('no_provider_key', 'over_budget', 'not_allowed', 'secret_in_input')
				or (provider_status is null and actual_charge_micro is null and counted_micro is not null and counted_micro = 0)) not valid`,
		// After calls, as recording a call does it. The other order can deadlock.
		"alter table call_findings add column in_input boolean not null default false",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
