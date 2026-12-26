package migrations

import (
	"context"

	"go.laravel.com/db"
)

// warnAboutInjection adds the switch for the detector's warnings. A warning may
// now also stand on a result that was read only in part: what was read was enough.
func warnAboutInjection(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		"alter table org_guard_settings add column warn_injection boolean not null default true",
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
				'injection_warning.enabled', 'injection_warning.disabled'
			))`,
		// "not valid" skips the check of every old row, while calls would have to
		// wait. They passed the old rule, which was stricter.
		`alter table calls
			drop constraint calls_guard_scanned_check,
			add constraint calls_guard_scanned_check check (
				guard_scanned
				or (guard_action = 'pass' and guard_score is null)
				or (guard_action = 'annotate' and guard_score is not null)
			) not valid`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
