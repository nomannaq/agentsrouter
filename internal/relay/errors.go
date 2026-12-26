package relay

import (
	"errors"
	"strings"
	"time"

	"app/internal/catalog"
	"app/internal/money"
)

var (
	ErrCallNotFound        = errors.New("call not found")
	ErrToolNotFound        = errors.New("tool not found")
	ErrInvalidArgs         = errors.New("invalid arguments")
	ErrUnpriced            = errors.New("tool has no usable price")
	ErrBusy                = errors.New("too many concurrent calls")
	ErrTooManyCalls        = errors.New("too many concurrent calls for one org")
	ErrNoCredential        = errors.New("no usable provider credential")
	ErrToolNotAllowed      = errors.New("tool not allowed for this key")
	ErrSiteNotAllowed      = errors.New("site not allowed for this key")
	ErrSecretInInput       = errors.New("input holds a secret")
	ErrCredentialRequired  = errors.New("provider credential required")
	ErrBudgetExceeded      = errors.New("budget exceeded")
	ErrReservationClosed   = errors.New("reservation is closed")
	ErrProviderTimeout     = errors.New("provider timed out")
	ErrCanceled            = errors.New("call canceled")
	ErrProviderUnreachable = errors.New("provider unreachable")
	ErrResponseTooLarge    = errors.New("provider response too large")
	ErrResponseUndecodable = errors.New("provider response encoding is unsupported")
)

// CallError carries the ID of a recorded call that failed or was refused.
type CallError struct {
	CallID int64
	Err    error
}

func (e *CallError) Error() string { return e.Err.Error() }

func (e *CallError) Unwrap() error { return e.Err }

// BudgetExceededError says which monthly budget has no room for a call.
type BudgetExceededError struct {
	// APIKeyID is 0 for the workspace's budget.
	APIKeyID int64
	Currency money.Currency
	Limit    money.Micro
	ResetsAt time.Time
}

func (e *BudgetExceededError) Error() string { return ErrBudgetExceeded.Error() }

func (e *BudgetExceededError) Unwrap() error { return ErrBudgetExceeded }

// ToolNotAllowedError says why a key may not use a tool, and so who can change it.
type ToolNotAllowedError struct {
	// App says that the key is a connected app.
	App bool
	// SendsOut says that the tool could carry data out, and the key can read
	// someone's account. Otherwise the key may not use this kind of tool.
	SendsOut bool
}

func (e *ToolNotAllowedError) Error() string { return ErrToolNotAllowed.Error() }

func (e *ToolNotAllowedError) Unwrap() error { return ErrToolNotAllowed }

// SiteNotAllowedError says why a key that is limited to some sites may not make a call.
type SiteNotAllowedError struct {
	// App says that the key is a connected app.
	App bool
	// Site isn't on the key's list. When it is empty, the site that Input leads
	// to can't be read, and when that is empty too, the call names no site.
	Site, Input string
}

func (e *SiteNotAllowedError) Error() string { return ErrSiteNotAllowed.Error() }

func (e *SiteNotAllowedError) Unwrap() error { return ErrSiteNotAllowed }

// SecretInInputError says which secret an input holds. Place is a JSON Pointer
// to it, and empty when the check didn't get to the end.
type SecretInInputError struct{ Rule, Place string }

func (e *SecretInInputError) Error() string { return ErrSecretInInput.Error() }

func (e *SecretInInputError) Unwrap() error { return ErrSecretInInput }

// InvalidArgsError holds the catalog's client-facing validation message.
type InvalidArgsError struct{ Detail string }

func (e *InvalidArgsError) Error() string { return e.Detail }

func (e *InvalidArgsError) Unwrap() error { return ErrInvalidArgs }

// invalidArgs turns a catalog validation error into the message agents see by
// cutting the catalog's prefixes off its text. tests/feature/tools_test.go pins
// the exact messages, so a change in the catalog's wording fails there.
func invalidArgs(err error) *InvalidArgsError {
	return &InvalidArgsError{Detail: strings.TrimPrefix(strings.TrimPrefix(err.Error(), catalog.ErrInvalidArgs.Error()+": "), "catalog: ")}
}
