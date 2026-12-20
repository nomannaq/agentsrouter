package migrations

import (
	"context"
	"errors"

	"go.laravel.com/db"
)

func requireOrgOwner(ctx context.Context) error {
	for _, statement := range []string{
		"set local lock_timeout = '2s'",
		`create function public.require_org_owner() returns trigger
language plpgsql security definer set search_path = pg_catalog, pg_temp as $$
declare
  checked_org_id bigint;
begin
  if tg_table_name = 'orgs' then
    checked_org_id := new.id;
  else
    checked_org_id := old.org_id;
  end if;

  -- Write a new row version to serialize checks even at repeatable read.
  -- Taking a lock alone would leave another transaction's snapshot unchanged.
  update public.orgs
    set updated_at = updated_at
    where id = checked_org_id and deleted_at is null;

  if found and not exists (
    select 1 from public.memberships where org_id = checked_org_id and role = 'owner'
  ) then
    raise exception using
      errcode = '23514',
      constraint = 'orgs_require_owner',
      message = 'An organisation needs at least one owner.';
  end if;
  return null;
end;
$$`,
		"revoke execute on function public.require_org_owner() from public, app",
		`create constraint trigger orgs_require_owner
  after insert or update of deleted_at on public.orgs
  deferrable initially deferred for each row
  when (new.deleted_at is null)
  execute function public.require_org_owner()`,
		`create constraint trigger memberships_keep_org_owner
  after delete or update of role, org_id on public.memberships
  deferrable initially deferred for each row
  when (old.role = 'owner')
  execute function public.require_org_owner()`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	// The trigger DDL locks both tables until commit. Validate existing rows
	// before those locks are released so no ownerless org can slip through.
	ownerless, err := db.SelectOne[bool](ctx, `select exists (
  select 1 from public.orgs o where o.deleted_at is null and not exists (
    select 1 from public.memberships m where m.org_id = o.id and m.role = 'owner'
  )
)`)
	if err != nil {
		return err
	}
	if ownerless {
		return errors.New("cannot require organisation owners while an active organisation has no owner")
	}
	return nil
}
