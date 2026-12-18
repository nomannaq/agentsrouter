package accounts

import "errors"

var (
	ErrInvalidRole   = errors.New("invalid role")
	ErrNotMember     = errors.New("not a member")
	ErrInvalidKey    = errors.New("invalid api key")
	ErrKeyNotFound   = errors.New("api key not found")
	ErrWeakKeySecret = errors.New("api key secret must be at least 32 bytes")
)
