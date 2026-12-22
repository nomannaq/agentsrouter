package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createExpireReservationsFunction adds the sweep for reservations a crash left
// open. Each one counts at its maximum: a call reserves just before it is sent,
// so the provider most likely got it. It crosses orgs, which nothing else in
// billing does.
func createExpireReservationsFunction(ctx context.Context) error {
	statements := []string{
		`create function expire_reservations(p_limit integer) returns bigint
language plpgsql volatile security definer
set search_path = pg_catalog, public
as $$
declare
    due_ids bigint[];
begin
    -- One sweep at a time: two could lock the same usage rows in different orders.
    if not pg_try_advisory_xact_lock(hashtext('expire_reservations')) then
        return 0;
    end if;

    select array_agg(id) into due_ids from (
        select id from reservations
        where state = 'reserved' and expires_at <= now()
        order by expires_at
        limit p_limit
        for update skip locked
    ) due;
    if due_ids is null then
        return 0;
    end if;

    update reservations
    set state = 'expired', actual_charge_micro = max_charge_micro, settled_at = now()
    where id = any(due_ids);

    -- Every key row before any workspace row, the order a call locks them in.
    -- Handling one reservation at a time deadlocks with calls being settled.
    update budget_usage u
    set reserved_micro = u.reserved_micro - held.amount, spent_micro = u.spent_micro + held.amount
    from (
        select org_id, api_key_id, currency, period_start, sum(max_charge_micro)::bigint as amount
        from reservations
        where id = any(due_ids) and api_key_id is not null
        group by org_id, api_key_id, currency, period_start
    ) held
    where u.org_id = held.org_id and u.api_key_id = held.api_key_id
        and u.currency = held.currency and u.period_start = held.period_start;

    update budget_usage u
    set reserved_micro = u.reserved_micro - held.amount, spent_micro = u.spent_micro + held.amount
    from (
        select org_id, currency, period_start, sum(max_charge_micro)::bigint as amount
        from reservations
        where id = any(due_ids)
        group by org_id, currency, period_start
    ) held
    where u.org_id = held.org_id and u.api_key_id is null
        and u.currency = held.currency and u.period_start = held.period_start;

    return cardinality(due_ids);
end
$$`,
		"revoke execute on function expire_reservations(integer) from public",
		"grant execute on function expire_reservations(integer) to app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
