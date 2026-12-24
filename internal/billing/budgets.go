package billing

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/accounts"
	"app/internal/money"
	"app/internal/orgdb"
)

// MaxLimit is the highest limit a budget can have: 1,000,000.00.
const MaxLimit money.Micro = 1_000_000_000_000

// Budget is this month's use of one currency by the workspace or by one key.
type Budget struct {
	// ID is 0 when no limit is set.
	ID int64
	// APIKeyID is 0 for the workspace.
	APIKeyID int64
	Currency money.Currency
	// Limit is nil when no limit is set.
	Limit *money.Micro
	// Reserved is held by calls that are still running.
	Reserved money.Micro
	Spent    money.Micro
	ResetsAt time.Time
}

// Remaining is what new calls can still use, never below zero: a limit may be
// lowered under what is already spent. It is nil when no limit is set.
func (b Budget) Remaining() *money.Micro {
	if b.Limit == nil {
		return nil
	}

	return new(max(0, *b.Limit-b.Spent-b.Reserved))
}

// UsedPercent is the share of the limit that is spent or held, rounded down and
// 100 at most. It is 0 without a limit, and for a limit of 0, which someone sets
// to stop every paid call.
func (b Budget) UsedPercent() int64 {
	if b.Limit == nil || *b.Limit == 0 {
		return 0
	}

	return min(100, int64(b.Spent+b.Reserved)*100/int64(*b.Limit))
}

// Budgets returns every limit and every use this month, for the workspace and
// all its keys, workspace first.
func (s *Service) Budgets(ctx context.Context, orgID int64) ([]Budget, error) {
	budgets, err := budgetsFor(ctx, orgID, nil)
	if err != nil {
		return nil, fmt.Errorf("billing: budgets: %w", err)
	}

	return budgets, nil
}

// KeyBudgets returns the limits that apply to one key: its own and the workspace's.
func (s *Service) KeyBudgets(ctx context.Context, orgID, keyID int64) ([]Budget, error) {
	budgets, err := budgetsFor(ctx, orgID, &keyID)
	if err != nil {
		return nil, fmt.Errorf("billing: key budgets: %w", err)
	}

	limits := make([]Budget, 0, len(budgets))
	for _, budget := range budgets {
		if budget.Limit != nil {
			limits = append(limits, budget)
		}
	}

	return limits, nil
}

// budgetsFor joins limits with this month's use. A nil keyID means every key.
func budgetsFor(ctx context.Context, orgID int64, keyID *int64) ([]Budget, error) {
	period := periodStart(date.Now(ctx))
	type row struct {
		ID       *int64       `db:"id"`
		APIKeyID int64        `db:"api_key_id"`
		Currency string       `db:"currency"`
		Limit    *money.Micro `db:"limit_micro"`
		Reserved money.Micro  `db:"reserved_micro"`
		Spent    money.Micro  `db:"spent_micro"`
	}
	var rows []row
	err := orgdb.Transaction(ctx, orgID, func(ctx context.Context) error {
		var err error
		rows, err = db.Select[row](ctx, `
			select limits.id,
				coalesce(limits.key_id, usage.key_id) as api_key_id,
				coalesce(limits.currency, usage.currency) as currency,
				limits.limit_micro,
				coalesce(usage.reserved_micro, 0) as reserved_micro,
				coalesce(usage.spent_micro, 0) as spent_micro
			from (
				select id, coalesce(api_key_id, 0) as key_id, currency, limit_micro
				from budgets
				where org_id = ? and (?::bigint is null or api_key_id is null or api_key_id = ?)
			) limits
			full join (
				select coalesce(api_key_id, 0) as key_id, currency, reserved_micro, spent_micro
				from budget_usage
				where org_id = ? and period_start = ? and (?::bigint is null or api_key_id is null or api_key_id = ?)
			) usage using (key_id, currency)
			order by api_key_id, currency desc`,
			orgID, keyID, keyID, orgID, period, keyID, keyID)
		return err
	})
	if err != nil {
		return nil, err
	}

	budgets := make([]Budget, 0, len(rows))
	for _, row := range rows {
		currency, err := money.ParseCurrency(row.Currency)
		if err != nil {
			return nil, err
		}
		budget := Budget{
			APIKeyID: row.APIKeyID, Currency: currency, Limit: row.Limit,
			Reserved: row.Reserved, Spent: row.Spent, ResetsAt: resetsAt(period),
		}
		if row.ID != nil {
			budget.ID = *row.ID
		}
		budgets = append(budgets, budget)
	}

	return budgets, nil
}

// SetBudget sets or replaces a monthly limit. keyID 0 is the workspace. A limit
// of 0 stops every paid call. A new limit applies to calls that haven't started.
func (s *Service) SetBudget(ctx context.Context, orgID, actorID, keyID int64, currency money.Currency, limit money.Micro) error {
	if limit < 0 || limit > MaxLimit {
		return fmt.Errorf("billing: set budget: %w", ErrInvalidLimit)
	}
	if _, err := money.ParseCurrency(string(currency)); err != nil {
		return fmt.Errorf("billing: set budget: %w", err)
	}

	err := orgdb.Transaction(ctx, orgID, func(ctx context.Context) error {
		now := date.Now(ctx).UTC()
		var previous struct {
			Limit *money.Micro `db:"limit_micro"`
		}
		err := db.SelectOneInto(ctx, &previous, `
			insert into budgets (org_id, api_key_id, currency, limit_micro, created_by, created_at, updated_at)
			values (?, nullif(?, 0), ?, ?, ?, ?, ?)
			on conflict (org_id, currency, api_key_id) do update
			set limit_micro = excluded.limit_micro, updated_at = excluded.updated_at
			returning old.limit_micro`,
			orgID, keyID, currency, limit, actorID, now, now)
		if db.FailureOf(err) == db.ForeignKeyViolation && keyID != 0 {
			return ErrKeyNotFound
		}
		if err != nil {
			return err
		}
		if previous.Limit != nil && *previous.Limit == limit {
			return nil
		}

		return s.accounts.RecordBudgetChange(ctx, orgID, actorID, accounts.BudgetChange{
			APIKeyID: keyID, Currency: currency, OldLimit: previous.Limit, NewLimit: &limit,
		})
	})
	if err != nil {
		return fmt.Errorf("billing: set budget: %w", err)
	}

	return nil
}

// RemoveBudget removes a limit. What was used this month stays counted.
func (s *Service) RemoveBudget(ctx context.Context, orgID, actorID, budgetID int64) error {
	err := orgdb.Transaction(ctx, orgID, func(ctx context.Context) error {
		var removed struct {
			APIKeyID int64          `db:"api_key_id"`
			Currency money.Currency `db:"currency"`
			Limit    money.Micro    `db:"limit_micro"`
		}
		err := db.SelectOneInto(ctx, &removed, `
			delete from budgets where id = ? and org_id = ?
			returning coalesce(api_key_id, 0) as api_key_id, currency, limit_micro`,
			budgetID, orgID)
		if db.IsNotFound(err) {
			return ErrBudgetNotFound
		}
		if err != nil {
			return err
		}

		return s.accounts.RecordBudgetChange(ctx, orgID, actorID, accounts.BudgetChange{
			APIKeyID: removed.APIKeyID, Currency: removed.Currency, OldLimit: &removed.Limit,
		})
	})
	if err != nil {
		return fmt.Errorf("billing: remove budget: %w", err)
	}

	return nil
}
