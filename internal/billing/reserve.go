package billing

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/money"
	"app/internal/orgdb"
)

const (
	// attempts is how often a transaction runs when the database reports a deadlock.
	attempts = 3
	// expiryGrace is how long after its call's timeout a reservation waits
	// before the sweep counts it as lost.
	expiryGrace = 5 * time.Minute
	// sweepBatch keeps each sweep transaction short, because it locks the usage
	// rows that running calls need.
	sweepBatch = 500
)

// ReserveRequest asks to hold a call's maximum price.
type ReserveRequest struct {
	OrgID int64
	// APIKeyID is 0 when no API key made the call. Only the workspace's budget applies then.
	APIKeyID       int64
	IdempotencyKey string
	Currency       money.Currency
	MaxCharge      money.Micro
	// Timeout is the longest the call can take.
	Timeout time.Duration
}

// Reserve holds a call's maximum price against the key's budget and the
// workspace's, or holds nothing and returns an *ExceededError. After any other
// error the commit may still have gone through; the same request again returns
// that reservation. Every reservation must end in Settle or Release; the sweep
// ends the others.
func (s *Service) Reserve(ctx context.Context, req ReserveRequest) (int64, error) {
	now := date.Now(ctx).UTC()
	period := periodStart(now)
	var id int64
	err := orgdb.TransactionWithAttempts(ctx, req.OrgID, attempts, func(ctx context.Context) error {
		var err error
		id, err = db.SelectOne[int64](ctx, `
			insert into reservations (
				org_id, api_key_id, idempotency_key, currency, period_start,
				max_charge_micro, state, expires_at, created_at
			) values (?, nullif(?, 0), ?, ?, ?, ?, ?, ?, ?)
			on conflict (org_id, idempotency_key) do nothing
			returning id`,
			req.OrgID, req.APIKeyID, req.IdempotencyKey, req.Currency, period,
			req.MaxCharge, ReservationReserved, now.Add(req.Timeout+expiryGrace), now)
		if db.IsNotFound(err) {
			// The same request again: its amount is already held.
			id, err = openReservation(ctx, req)
			return err
		}
		if err != nil {
			return err
		}

		// Always the key before the workspace. Every writer locks them in this order.
		if req.APIKeyID != 0 {
			if err := hold(ctx, req, req.APIKeyID, period); err != nil {
				return err
			}
		}
		return hold(ctx, req, 0, period)
	})
	if err != nil {
		return 0, fmt.Errorf("billing: reserve: %w", err)
	}

	return id, nil
}

func openReservation(ctx context.Context, req ReserveRequest) (int64, error) {
	id, err := db.SelectOne[int64](ctx, `
		select id from reservations
		where org_id = ? and idempotency_key = ? and api_key_id is not distinct from nullif(?, 0)
			and currency = ? and max_charge_micro = ? and state = ?`,
		req.OrgID, req.IdempotencyKey, req.APIKeyID, req.Currency, req.MaxCharge, ReservationReserved)
	if db.IsNotFound(err) {
		return 0, ErrIdempotencyKeyReused
	}

	return id, err
}

// hold adds the maximum charge to one usage row if that row's budget allows it.
// keyID 0 is the workspace. The month's first call inserts the row, so both
// halves of the statement check the limit. A call that costs nothing always
// fits, even when a limit was lowered below what is spent.
func hold(ctx context.Context, req ReserveRequest, keyID int64, period date.Date) error {
	result, err := db.Exec(ctx, `
		insert into budget_usage as usage (org_id, api_key_id, currency, period_start, reserved_micro)
		select new.org_id, new.api_key_id, new.currency, new.period_start, new.amount
		from (values (?::bigint, nullif(?::bigint, 0), ?::text, ?::date, ?::bigint))
			as new (org_id, api_key_id, currency, period_start, amount)
		where not exists (
			select from budgets
			where budgets.org_id = new.org_id and budgets.currency = new.currency
				and budgets.api_key_id is not distinct from new.api_key_id
				and budgets.limit_micro < new.amount
		)
		on conflict (org_id, currency, period_start, api_key_id) do update
		set reserved_micro = usage.reserved_micro + excluded.reserved_micro
		where not exists (
			select from budgets
			where budgets.org_id = usage.org_id and budgets.currency = usage.currency
				and budgets.api_key_id is not distinct from usage.api_key_id
				and excluded.reserved_micro > 0
				and budgets.limit_micro < usage.spent_micro + usage.reserved_micro + excluded.reserved_micro
		)`,
		req.OrgID, keyID, req.Currency, period, req.MaxCharge)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 1 {
		return nil
	}

	limit, err := db.SelectOne[money.Micro](ctx, `
		select limit_micro from budgets
		where org_id = ? and currency = ? and api_key_id is not distinct from nullif(?::bigint, 0)`,
		req.OrgID, req.Currency, keyID)
	if db.IsNotFound(err) {
		// The limit that refused the call was removed just now, so nothing limits it.
		return hold(ctx, req, keyID, period)
	}
	if err != nil {
		return err
	}

	return &ExceededError{APIKeyID: keyID, Currency: req.Currency, Limit: limit, ResetsAt: resetsAt(period)}
}

// Settle replaces the held maximum with charge. Settling again with the same
// charge is success. A reservation that ended another way is ErrReservationClosed.
func (s *Service) Settle(ctx context.Context, orgID, reservationID int64, charge money.Micro) error {
	if err := closeReservation(ctx, orgID, reservationID, ReservationSettled, &charge); err != nil {
		return fmt.Errorf("billing: settle: %w", err)
	}

	return nil
}

// Release gives the held maximum back, for a call that was never sent.
func (s *Service) Release(ctx context.Context, orgID, reservationID int64) error {
	if err := closeReservation(ctx, orgID, reservationID, ReservationReleased, nil); err != nil {
		return fmt.Errorf("billing: release: %w", err)
	}

	return nil
}

// closeReservation moves a reservation to a final state and its usage rows
// with it. charge is nil when nothing counts.
func closeReservation(ctx context.Context, orgID, id int64, to ReservationState, charge *money.Micro) error {
	return orgdb.TransactionWithAttempts(ctx, orgID, attempts, func(ctx context.Context) error {
		now := date.Now(ctx).UTC()
		var settledAt, releasedAt *time.Time
		var spent money.Micro
		if charge != nil {
			settledAt, spent = &now, *charge
		} else {
			releasedAt = &now
		}

		var held heldAmount
		err := db.SelectOneInto(ctx, &held, `
			update reservations
			set state = ?, actual_charge_micro = ?, settled_at = ?, released_at = ?
			where id = ? and org_id = ? and state = any(?::text[])
			returning api_key_id, currency, period_start, max_charge_micro`,
			to, charge, settledAt, releasedAt, id, orgID, reservationFrom(to))
		if db.IsNotFound(err) {
			return alreadyClosed(ctx, orgID, id, to, charge)
		}
		if err != nil {
			return err
		}

		// The key before the workspace, as in Reserve.
		if held.APIKeyID != nil {
			if err := unhold(ctx, "api_key_id = ?", held, spent, orgID, *held.APIKeyID); err != nil {
				return err
			}
		}
		return unhold(ctx, "api_key_id is null", held, spent, orgID)
	})
}

type heldAmount struct {
	APIKeyID  *int64         `db:"api_key_id"`
	Currency  money.Currency `db:"currency"`
	Period    date.Date      `db:"period_start"`
	MaxCharge money.Micro    `db:"max_charge_micro"`
}

// unhold takes the held maximum off one usage row and adds what was spent.
// The row is in the month the call reserved in, even if that month is over.
func unhold(ctx context.Context, scope string, held heldAmount, spent money.Micro, orgID int64, keyID ...any) error {
	args := append([]any{held.MaxCharge, spent, orgID, held.Currency, held.Period}, keyID...)
	result, err := db.Exec(ctx, `
		update budget_usage
		set reserved_micro = reserved_micro - ?, spent_micro = spent_micro + ?
		where org_id = ? and currency = ? and period_start = ? and `+scope, args...)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("%d usage rows for a reservation, want 1", n)
	}

	return nil
}

// alreadyClosed explains why no reservation moved: a repeat of the same
// request is success.
func alreadyClosed(ctx context.Context, orgID, id int64, to ReservationState, charge *money.Micro) error {
	var row struct {
		State        string       `db:"state"`
		ActualCharge *money.Micro `db:"actual_charge_micro"`
	}
	err := db.SelectOneInto(ctx, &row, "select state, actual_charge_micro from reservations where id = ? and org_id = ?", id, orgID)
	if db.IsNotFound(err) {
		return ErrReservationNotFound
	}
	if err != nil {
		return err
	}
	state, err := ParseReservationState(row.State)
	if err != nil {
		return err
	}
	sameCharge := (charge == nil && row.ActualCharge == nil) ||
		(charge != nil && row.ActualCharge != nil && *charge == *row.ActualCharge)
	if state == to && sameCharge {
		return nil
	}

	return fmt.Errorf("%w: %s", ErrReservationClosed, state)
}

// ExpireReservations counts every overdue reservation at its maximum and
// returns how many there were. A second run finds nothing left to expire.
func (s *Service) ExpireReservations(ctx context.Context) (int64, error) {
	var total int64
	for {
		n, err := db.TransactionValueWithAttempts(ctx, attempts, func(ctx context.Context) (int64, error) {
			return db.SelectOne[int64](ctx, "select expire_reservations(?)", sweepBatch)
		})
		if err != nil {
			return total, fmt.Errorf("billing: expire reservations: %w", err)
		}
		total += n
		if n < sweepBatch {
			return total, nil
		}
	}
}
