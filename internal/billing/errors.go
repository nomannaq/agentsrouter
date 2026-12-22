package billing

import (
	"errors"
	"fmt"
	"time"

	"app/internal/money"
)

var (
	// ErrBudgetExceeded means a call's maximum price does not fit in a budget.
	ErrBudgetExceeded = errors.New("budget exceeded")
	// ErrReservationNotFound means the org has no such reservation.
	ErrReservationNotFound = errors.New("reservation not found")
	// ErrReservationClosed means the reservation already ended another way,
	// such as the sweep expiring it before a late answer arrived.
	ErrReservationClosed = errors.New("reservation is closed")
	// ErrIdempotencyKeyReused means the key belongs to a different or a finished reservation.
	ErrIdempotencyKeyReused = errors.New("idempotency key reused")
	// ErrInvalidLimit means a limit is negative or above MaxLimit.
	ErrInvalidLimit = errors.New("invalid budget limit")
	// ErrBudgetNotFound means the org has no such budget.
	ErrBudgetNotFound = errors.New("budget not found")
	// ErrKeyNotFound means the org has no such API key.
	ErrKeyNotFound = errors.New("api key not found")
)

// ExceededError says which budget refused a call. It unwraps to ErrBudgetExceeded.
type ExceededError struct {
	// APIKeyID is 0 for the workspace's budget.
	APIKeyID int64
	Currency money.Currency
	Limit    money.Micro
	ResetsAt time.Time
}

func (e *ExceededError) Error() string {
	return fmt.Sprintf("budget of %s %s exceeded", e.Limit.Decimal(), e.Currency)
}

func (e *ExceededError) Unwrap() error { return ErrBudgetExceeded }
