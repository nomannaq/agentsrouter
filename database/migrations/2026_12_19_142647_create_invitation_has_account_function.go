package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createInvitationHasAccountFunction reports whether the invited email of a
// pending, unexpired invitation already has an account, so a guest holding the
// link is sent to log in or to sign up. Like invitation_token_exists it returns
// only a boolean, never the email or the org. Sign-up already tells anyone
// whether an email is taken, so this reveals nothing new, and only to the link holder.
func createInvitationHasAccountFunction(ctx context.Context) error {
	statements := []string{
		`create function invitation_has_account(p_token_hash text)
returns boolean
language sql stable security definer
set search_path = pg_catalog, public
as $$ select exists (
    select 1
    from invitations
    join orgs on orgs.id = invitations.org_id
    join users on lower(users.email) = lower(invitations.email)
    where invitations.token_hash = p_token_hash
      and invitations.state = 'pending'
      and invitations.expires_at > now()
      and orgs.deleted_at is null
) $$`,
		"revoke execute on function invitation_has_account(text) from public",
		"grant execute on function invitation_has_account(text) to app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
