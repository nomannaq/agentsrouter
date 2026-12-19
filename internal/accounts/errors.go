package accounts

import "errors"

var (
	ErrInvalidRole          = errors.New("invalid role")
	ErrNotMember            = errors.New("not a member")
	ErrInvalidKey           = errors.New("invalid api key")
	ErrKeyNotFound          = errors.New("api key not found")
	ErrWeakKeySecret        = errors.New("api key secret must be at least 32 bytes")
	ErrRoleTooHigh          = errors.New("role is too high")
	ErrAlreadyMember        = errors.New("already a member")
	ErrAlreadyInvited       = errors.New("already invited")
	ErrInvitationNotFound   = errors.New("invitation not found")
	ErrInvitationNotPending = errors.New("invitation is not pending")
	ErrInvalidTransition    = errors.New("invalid transition")
	ErrLastOwner            = errors.New("last owner")
)
