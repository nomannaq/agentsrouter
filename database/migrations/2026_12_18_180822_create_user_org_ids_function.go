package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createUserOrgIdsFunction lists a user's org IDs in the order they joined,
// across orgs, before an org is known. It returns IDs only.
func createUserOrgIdsFunction(ctx context.Context) error {
	statements := []string{
		`create function user_org_ids(p_user_id bigint) returns setof bigint
language sql stable security definer
set search_path = pg_catalog, public
as $$ select org_id from memberships where user_id = p_user_id order by id $$`,
		"revoke execute on function user_org_ids(bigint) from public",
		"grant execute on function user_org_ids(bigint) to app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
