package relay

import (
	"errors"
	"strings"

	"app/internal/catalog"
)

var (
	ErrToolNotFound        = errors.New("tool not found")
	ErrInvalidArgs         = errors.New("invalid arguments")
	ErrUnpriced            = errors.New("tool has no usable price")
	ErrBusy                = errors.New("too many concurrent calls")
	ErrNoCredential        = errors.New("no usable provider credential")
	ErrCredentialRequired  = errors.New("provider credential required")
	ErrProviderTimeout     = errors.New("provider timed out")
	ErrCanceled            = errors.New("call canceled")
	ErrProviderUnreachable = errors.New("provider unreachable")
	ErrResponseTooLarge    = errors.New("provider response too large")
	ErrResponseUndecodable = errors.New("provider response encoding is unsupported")
)

// CallError carries the ID of a recorded call that failed.
type CallError struct {
	CallID int64
	Err    error
}

func (e *CallError) Error() string { return e.Err.Error() }

func (e *CallError) Unwrap() error { return e.Err }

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
