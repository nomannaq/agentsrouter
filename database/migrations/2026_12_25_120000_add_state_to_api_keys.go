package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addStateToApiKeys lets people turn an API key off and on again. Until now a
// key worked until it was revoked, which is for good. revoked_at stays, and says
// when. Apps can't be disabled: people disconnect them and sign in again.
func addStateToApiKeys(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		"alter table api_keys add column state text not null default 'active'",
		"update api_keys set state = 'revoked' where revoked_at is not null",
		`alter table api_keys
			add constraint api_keys_state_check check (state in ('active', 'disabled', 'revoked')),
			add constraint api_keys_revoked_at_check check ((state = 'revoked') = (revoked_at is not null)),
			add constraint api_keys_app_state_check check (kind = 'key' or state <> 'disabled')`,
		// The same function as before, except that it asks for the state. It keeps its grants.
		`create or replace function api_key_lookup(p_hash text) returns table (key_id bigint, org_id bigint)
language sql stable security definer
set search_path = pg_catalog, public
as $$ select api_keys.id, api_keys.org_id
from api_keys
join orgs on orgs.id = api_keys.org_id
where api_keys.hash = p_hash
  and api_keys.state = 'active'
  and (api_keys.expires_at is null or api_keys.expires_at > now())
  and orgs.deleted_at is null $$`,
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
