package relay

import (
	"context"
	"fmt"
	"io"
	"time"

	"app/internal/catalog"
	"app/internal/money"
)

// Credential is a provider key opened for one call.
type Credential struct {
	ID       int64
	Revision int64
	Secret   []byte
}

// Format keeps the secret out of every fmt verb.
func (c Credential) Format(w fmt.State, _ rune) {
	_, _ = io.WriteString(w, "relay.Credential{Secret:[REDACTED]}")
}

// Credentials finds an org's usable key for an approved provider and records its use.
// ProviderKey returns ErrNoCredential when no usable and approved key exists.
// ReportUse records a completed call against the revision it used.
type Credentials interface {
	ProviderKey(ctx context.Context, orgID int64, providerID string) (Credential, error)
	ReportUse(ctx context.Context, orgID int64, cred Credential, status catalog.KeyStatus) error
}

// ReserveRequest asks to hold a call's maximum price before it is sent.
type ReserveRequest struct {
	OrgID, APIKeyID int64
	IdempotencyKey  string
	Currency        money.Currency
	MaxCharge       money.Micro
	Timeout         time.Duration
}

// Reserver holds a call's maximum price and returns the reservation's ID, or
// holds nothing and returns a *BudgetExceededError. After any other error it
// may have held the price. Repeating the same request returns that reservation.
type Reserver interface {
	Reserve(ctx context.Context, req ReserveRequest) (int64, error)
}

// Settler ends a reservation, once: with what the call cost, or with nothing.
// It returns ErrReservationClosed when the reservation already ended another way.
// It joins a transaction that is open on ctx.
type Settler interface {
	Settle(ctx context.Context, orgID, reservationID int64, charge money.Micro) error
	Release(ctx context.Context, orgID, reservationID int64) error
}

// Budgets is both halves of a reservation.
type Budgets interface {
	Reserver
	Settler
}
