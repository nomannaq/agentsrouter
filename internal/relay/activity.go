package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/internal/catalog"
	"app/internal/money"
	"app/internal/orgdb"
)

// failedSQL picks the calls that Succeeded reports false for.
const failedSQL = "(outcome <> 'completed' or provider_status not between 200 and 299)"

// RecordedCall is a call that we sent to a provider, tried to send, or refused
// for want of a provider key or budget.
type RecordedCall struct {
	ID        int64     `db:"id"`
	CreatedAt time.Time `db:"created_at"`
	// APIKeyID is the key or connected app that made the call, and nil once its row is gone.
	APIKeyID   *int64  `db:"api_key_id"`
	ProviderID string  `db:"provider_id"`
	ToolID     string  `db:"tool_id"`
	Outcome    outcome `db:"outcome"`
	// Status is the provider's HTTP status, and nil when it never answered.
	Status     *int           `db:"provider_status"`
	DurationMS int64          `db:"duration_ms"`
	Currency   money.Currency `db:"currency"`
	Maximum    money.Micro    `db:"max_charge_micro"`
	// Actual is nil when the answer didn't say what the call cost.
	Actual *money.Micro `db:"actual_charge_micro"`
	// Counted is what the call counted against budgets. It is nil only for old
	// calls whose price wasn't known.
	Counted *money.Micro `db:"counted"`
}

// Succeeded reports whether the provider answered with a 2xx status.
func (c RecordedCall) Succeeded() bool {
	return c.Outcome == outcomeCompleted && c.Status != nil && *c.Status >= 200 && *c.Status < 300
}

// CallFilter narrows the recorded calls. Zero fields don't filter.
type CallFilter struct {
	Since      time.Time
	APIKeyID   int64
	ProviderID string
	FailedOnly bool
}

// CallTotals adds up the calls priced in one currency.
type CallTotals struct {
	Currency money.Currency `db:"currency"`
	Calls    int64          `db:"calls"`
	Failed   int64          `db:"failed"`
	Counted  money.Micro    `db:"counted"`
}

// Calls lists the org's calls, newest first.
func (s *Service) Calls(ctx context.Context, orgID int64, filter CallFilter, page pagination.Page) (*pagination.CursorPaginator[RecordedCall], error) {
	var calls *pagination.CursorPaginator[RecordedCall]
	err := orgdb.Transaction(ctx, orgID, func(ctx context.Context) error {
		var err error
		calls, err = selectCalls(filter.query(orgID)).Latest("created_at").Latest("id").CursorPaginate[RecordedCall](ctx, page)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("relay: calls: %w", err)
	}
	for _, call := range calls.Items() {
		if _, err := parseOutcome(string(call.Outcome)); err != nil {
			return nil, err
		}
	}

	return calls, nil
}

// CallTotals adds up the org's calls, one entry for each currency.
func (s *Service) CallTotals(ctx context.Context, orgID int64, filter CallFilter) ([]CallTotals, error) {
	var totals []CallTotals
	err := orgdb.Transaction(ctx, orgID, func(ctx context.Context) error {
		var err error
		totals, err = filter.query(orgID).Select("currency").
			SelectRaw("count(*) as calls").
			SelectRaw("count(*) filter (where " + failedSQL + ") as failed").
			SelectRaw("coalesce(sum(coalesce(counted_micro, actual_charge_micro)), 0)::bigint as counted").
			GroupBy("currency").OrderBy("currency").Get[CallTotals](ctx)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("relay: call totals: %w", err)
	}

	return totals, nil
}

// Call returns one of the org's calls and the price lines it was charged with.
// A call that is not in the org is ErrCallNotFound.
func (s *Service) Call(ctx context.Context, orgID, id int64) (RecordedCall, []catalog.PriceLine, error) {
	var row struct {
		RecordedCall
		PriceLines string `db:"price_lines"`
	}
	err := orgdb.Transaction(ctx, orgID, func(ctx context.Context) error {
		return selectCalls(db.Table("calls")).SelectRaw("price_lines::text as price_lines").
			WhereEq("org_id", orgID).WhereEq("id", id).FirstInto(ctx, &row)
	})
	if db.IsNotFound(err) {
		return RecordedCall{}, nil, ErrCallNotFound
	}
	if err != nil {
		return RecordedCall{}, nil, fmt.Errorf("relay: call: %w", err)
	}
	if _, err := parseOutcome(string(row.Outcome)); err != nil {
		return RecordedCall{}, nil, err
	}
	var lines []catalog.PriceLine
	if err := json.Unmarshal([]byte(row.PriceLines), &lines); err != nil {
		return RecordedCall{}, nil, fmt.Errorf("relay: call price lines: %w", err)
	}

	return row.RecordedCall, lines, nil
}

func (f CallFilter) query(orgID int64) *db.Query {
	return db.Table("calls").WhereEq("org_id", orgID).WhereGe("created_at", f.Since).
		WhereEqIf(f.APIKeyID != 0, "api_key_id", f.APIKeyID).
		WhereEqIf(f.ProviderID != "", "provider_id", f.ProviderID).
		When(f.FailedOnly, func(q *db.Query) *db.Query { return q.WhereRaw(failedSQL) })
}

func selectCalls(q *db.Query) *db.Query {
	return q.Select("id", "created_at", "api_key_id", "provider_id", "tool_id", "outcome", "provider_status",
		"duration_ms", "currency", "max_charge_micro", "actual_charge_micro").
		SelectRaw("coalesce(counted_micro, actual_charge_micro) as counted")
}
