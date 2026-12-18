package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createInvitationFunctions(ctx context.Context) error {
	if err := createInvitationByToken(ctx); err != nil {
		return err
	}

	return createExpireInvitations(ctx)
}

// createInvitationByToken looks up an invitation by its token hash and the
// invitee's email, before an org is known. A wrong token or a different email
// returns nothing, so the page cannot be used to learn whom an invitation is for.
func createInvitationByToken(ctx context.Context) error {
	statements := []string{
		`create function invitation_by_token(p_token_hash text, p_email text)
returns table (invitation_id bigint, org_id bigint, org_name text, role text, state text, expires_at timestamp)
language sql stable security definer
set search_path = pg_catalog, public
as $$ select invitations.id, invitations.org_id, orgs.name::text, invitations.role, invitations.state, invitations.expires_at
from invitations
join orgs on orgs.id = invitations.org_id
where invitations.token_hash = p_token_hash
  and lower(invitations.email) = lower(p_email)
  and orgs.deleted_at is null $$`,
		"revoke execute on function invitation_by_token(text, text) from public",
		"grant execute on function invitation_by_token(text, text) to app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}

// createExpireInvitations marks every pending invitation past its expiry as
// expired. It is the one cross-org write: nothing else updates invitations
// outside inOrg.
func createExpireInvitations(ctx context.Context) error {
	statements := []string{
		`create function expire_invitations() returns bigint
language sql volatile security definer
set search_path = pg_catalog, public
as $$ with expired as (
    update invitations
    set state = 'expired', updated_at = now()
    where state = 'pending' and expires_at <= now()
    returning 1
) select count(*) from expired $$`,
		"revoke execute on function expire_invitations() from public",
		"grant execute on function expire_invitations() to app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
