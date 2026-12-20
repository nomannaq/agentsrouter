package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createInvitationsForEmailFunction lists the invitations sent to an email,
// before an org is known. The caller passes only a signed-in user's verified
// email, so onboarding can offer to join without the link: the verified email,
// not the token, is what allows accepting.
func createInvitationsForEmailFunction(ctx context.Context) error {
	statements := []string{
		`create function invitations_for_email(p_email text)
returns table (invitation_id bigint, org_id bigint, org_name text, role text, state text, expires_at timestamp)
language sql stable security definer
set search_path = pg_catalog, public
as $$ select invitations.id, invitations.org_id, orgs.name::text, invitations.role, invitations.state, invitations.expires_at
from invitations
join orgs on orgs.id = invitations.org_id
where lower(invitations.email) = lower(p_email)
  and orgs.deleted_at is null
order by invitations.created_at desc $$`,
		"revoke execute on function invitations_for_email(text) from public",
		"grant execute on function invitations_for_email(text) to app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
