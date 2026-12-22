package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createOauthFunctions adds the lookups that run before an org is known, by
// the hash of a code or a token, and the hourly clean-up across orgs. The
// lookups return IDs and whether the token still works, nothing else.
func createOauthFunctions(ctx context.Context) error {
	statements := []string{
		`create function oauth_code_lookup(p_hash text) returns table (grant_id bigint, org_id bigint)
language sql stable security definer
set search_path = pg_catalog, public
as $$ select oauth_grants.id, oauth_grants.org_id
from oauth_grants
join orgs on orgs.id = oauth_grants.org_id
where oauth_grants.code_hash = p_hash
  and orgs.deleted_at is null $$`,
		"revoke execute on function oauth_code_lookup(text) from public",
		"grant execute on function oauth_code_lookup(text) to app",

		// An ended token is still found, so it isn't mistaken for a made-up one.
		`create function oauth_token_lookup(p_hash text)
returns table (token_id bigint, grant_id bigint, key_id bigint, org_id bigint, usable boolean)
language sql stable security definer
set search_path = pg_catalog, public
as $$ select oauth_tokens.id, oauth_grants.id, api_keys.id, oauth_tokens.org_id,
    oauth_tokens.expires_at > now()
        and oauth_grants.revoked_at is null
        and api_keys.revoked_at is null
        and (api_keys.expires_at is null or api_keys.expires_at > now())
        and orgs.deleted_at is null
from oauth_tokens
join oauth_grants on oauth_grants.id = oauth_tokens.grant_id
join api_keys on api_keys.id = oauth_grants.api_key_id
join orgs on orgs.id = oauth_tokens.org_id
where oauth_tokens.hash = p_hash $$`,
		"revoke execute on function oauth_token_lookup(text) from public",
		"grant execute on function oauth_token_lookup(text) to app",

		// Tokens stay for 30 days after they expire, so an app that comes back
		// after a holiday is asked to refresh and isn't counted as guessing.
		`create function prune_oauth() returns void
language sql volatile security definer
set search_path = pg_catalog, public
as $$
delete from oauth_tokens where expires_at < now() - interval '30 days';
delete from oauth_grants
where created_at < now() - interval '1 day'
  and not exists (select 1 from oauth_tokens where oauth_tokens.grant_id = oauth_grants.id);
$$`,
		"revoke execute on function prune_oauth() from public",
		"grant execute on function prune_oauth() to app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
