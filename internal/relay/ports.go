package relay

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"app/internal/catalog"
	"app/internal/money"
)

// Credential is a provider key, or a person's linked account, opened for one call.
type Credential struct {
	ID       int64
	Revision int64
	// Account says ID is a linked account's and not a provider key's.
	Account bool
	Secret  []byte
}

// Format keeps the secret out of every fmt verb.
func (c Credential) Format(w fmt.State, _ rune) {
	_, _ = io.WriteString(w, "relay.Credential{Secret:[REDACTED]}")
}

// Credentials says whether an API key may make a call, finds what a call to an
// approved provider is made with, and records its use: the org's provider key, or
// for a provider that uses accounts the one that this API key may use. Allow
// returns a *ToolNotAllowedError when the key's rules forbid the tool, and a
// *SiteNotAllowedError when they forbid a site that args leads to.
// Credential returns ErrNoCredential when there is none. ReportUse records a
// completed call against the revision it used.
type Credentials interface {
	Allow(ctx context.Context, orgID, apiKeyID int64, tool catalog.Tool, args catalog.Args) error
	Credential(ctx context.Context, orgID, apiKeyID int64, provider catalog.Provider) (Credential, error)
	ReportUse(ctx context.Context, orgID int64, cred Credential, status catalog.KeyStatus) error
}

// SecretStatus says how far a result was checked for secrets. Agents see it in
// X-AR-Secrets, and it is stored with the call.
type SecretStatus string

const (
	SecretsClean    SecretStatus = "clean"
	SecretsRedacted SecretStatus = "redacted"
	// SecretsUnchecked is for a result that was checked only in part or not at all.
	SecretsUnchecked SecretStatus = "unchecked"
)

// GuardStatus says whether a result may hold instructions to the agent. Agents
// see it in X-AR-Guard.
type GuardStatus string

const (
	GuardClean   GuardStatus = "clean"
	GuardFlagged GuardStatus = "flagged"
	// GuardUnscanned is for a result that wasn't read, or only in part without
	// finding anything there.
	GuardUnscanned GuardStatus = "unscanned"
)

// Guard is what the check for instructions to the agent said about a result.
type Guard struct {
	Status GuardStatus
	// Score is from 0 to 1. It means nothing for GuardUnscanned.
	Score float64
	// Whole is false for a result that was flagged before all of it was read.
	Whole bool
}

// RuleInjection is the rule of the finding that a flagged result has.
const RuleInjection = "prompt-injection"

// Finding is something found in a call: which rule and where, never the text.
type Finding struct {
	Rule, Confidence, Place string
	// Removed says that it was taken out of the result, or that the call was
	// refused when it is in the input.
	Removed bool
	// InInput says that it was in the call's input, and not in its result. The
	// relay sets it.
	InInput bool
}

// Screening is a result as the agent may have it.
type Screening struct {
	Body     []byte
	Changed  bool
	Secrets  SecretStatus
	Guard    Guard
	Findings []Finding
}

// InputScreening says whether a call may be sent. Findings has the ones that
// a rule is sure about first.
type InputScreening struct {
	Refuse bool
	// Finished is false when not all of the input was checked.
	Finished bool
	Findings []Finding
}

// Screener checks what a call sends and what comes back. Screen checks a result
// before the agent gets it, and may change the values in header. It never fails:
// what it can't check it returns as SecretsUnchecked and GuardUnscanned.
type Screener interface {
	ScreenInput(ctx context.Context, orgID int64, args []byte) InputScreening
	Screen(ctx context.Context, orgID int64, header http.Header, body []byte) Screening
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
