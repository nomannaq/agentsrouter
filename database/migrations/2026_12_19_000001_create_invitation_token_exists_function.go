package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createInvitationTokenExistsFunction reports whether a token hash belongs to
// a pending, unexpired invitation for an org that still exists. It returns
// only a boolean: the page must not learn the invited email or the org.
func createInvitationTokenExistsFunction(ctx context.Context) error {
	statements := []string{
		`create function invitation_token_exists(p_token_hash text)
returns boolean
language sql stable security definer
set search_path = pg_catalog, public
as $$ select exists (
    select 1
    from invitations
    join orgs on orgs.id = invitations.org_id
    where invitations.token_hash = p_token_hash
      and invitations.state = 'pending'
      and invitations.expires_at > now()
      and orgs.deleted_at is null
) $$`,
		"revoke execute on function invitation_token_exists(text) from public",
		"grant execute on function invitation_token_exists(text) to app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
