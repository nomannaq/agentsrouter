package relay

import "errors"

var (
	ErrToolNotFound        = errors.New("tool not found")
	ErrInvalidArgs         = errors.New("invalid arguments")
	ErrUnpriced            = errors.New("tool has no usable price")
	ErrNoCredential        = errors.New("no usable provider credential")
	ErrCredentialRequired  = errors.New("provider credential required")
	ErrProviderTimeout     = errors.New("provider timed out")
	ErrCanceled            = errors.New("call canceled")
	ErrProviderUnreachable = errors.New("provider unreachable")
	ErrResponseTooLarge    = errors.New("provider response too large")
	ErrResponseUndecodable = errors.New("provider response encoding is unsupported")
)
