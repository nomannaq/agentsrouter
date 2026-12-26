package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createOrgGuardSettingsTable keeps how an org wants its tool results checked.
// An org without a row has the defaults.
func createOrgGuardSettingsTable(ctx context.Context) error {
	if _, err := db.Exec(ctx, "set local lock_timeout = '2s'"); err != nil {
		return err
	}
	if err := schema.Create(ctx, "org_guard_settings", func(table *schema.Blueprint) {
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		table.Boolean("remove_secrets").Default(true)
		table.TimestampTZ("updated_at")

		table.Primary("org_id")
	}); err != nil {
		return err
	}
	if err := isolateByOrg(ctx, "org_guard_settings"); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `alter table audit_events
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
			'secret_removal.enabled', 'secret_removal.disabled'
		))`)

	return err
}
