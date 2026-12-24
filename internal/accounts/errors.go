package accounts

import "errors"

var (
	ErrInvalidRole          = errors.New("invalid role")
	ErrNotMember            = errors.New("not a member")
	ErrInvalidKey           = errors.New("invalid api key")
	ErrKeyNotFound          = errors.New("api key not found")
	ErrWeakKeySecret        = errors.New("api key secret must be at least 32 bytes")
	ErrInvalidKeyring       = errors.New("accounts: invalid provider keyring")
	ErrSealedKey            = errors.New("accounts: sealed provider key can't be opened")
	ErrRoleTooHigh          = errors.New("role is too high")
	ErrAlreadyMember        = errors.New("already a member")
	ErrAlreadyInvited       = errors.New("already invited")
	ErrInvitationNotFound   = errors.New("invitation not found")
	ErrInvitationNotPending = errors.New("invitation is not pending")
	ErrInvalidTransition    = errors.New("invalid transition")
	ErrLastOwner            = errors.New("last owner")
)

var (
	// ErrInvalidCategories means a choice of tools is empty or names an unknown category.
	ErrInvalidCategories = errors.New("invalid tool categories")
	// ErrCategoryNotAllowed means a key may not use this kind of tool.
	ErrCategoryNotAllowed = errors.New("tool category is not allowed for this key")
	// ErrSendingOutNotAllowed means a key that can read someone's account may not
	// use a tool that could carry data out.
	ErrSendingOutNotAllowed = errors.New("sending data out is not allowed for this key")
	// ErrAddressNotAllowed means the key works, but not from this IP address.
	ErrAddressNotAllowed = errors.New("address is not allowed for this key")
)

var (
	// ErrInvalidGrant means a code or refresh token can't be exchanged. OAuth has
	// one error for every reason, so that an attacker doesn't learn which it was.
	ErrInvalidGrant = errors.New("invalid grant")
	// ErrInvalidToken means an access token doesn't work: unknown, expired, or its app was disconnected.
	ErrInvalidToken = errors.New("invalid access token")
)

// ErrInvalidProviderRequest means the provider name or use case has an invalid length.
var ErrInvalidProviderRequest = errors.New("invalid provider request")

var (
	// ErrMissingProviderApproval means a service has no provider approval check.
	ErrMissingProviderApproval = errors.New("provider approval check is required")
	// ErrProviderNotAllowed means the provider is unknown or has no BYOK approval.
	ErrProviderNotAllowed = errors.New("provider does not allow customer keys")
	// ErrInvalidProviderKey means a supplied key fails input validation.
	ErrInvalidProviderKey = errors.New("invalid provider key")
	// ErrProviderKeyNotFound means the org has no matching provider key.
	ErrProviderKeyNotFound = errors.New("provider key not found")
	// ErrProviderKeyTransition means the current state does not allow the requested change.
	ErrProviderKeyTransition = errors.New("invalid provider key transition")
	// ErrProviderKeyUnusable means the key is invalid or disabled.
	ErrProviderKeyUnusable = errors.New("provider key is unusable")
)

var (
	// ErrLinkedAccountNotFound means there is no such account, or this key or person can't use it.
	ErrLinkedAccountNotFound = errors.New("linked account not found")
	// ErrLinkedAccountExpired means the person has to sign in to the app again.
	ErrLinkedAccountExpired = errors.New("linked account expired")
	// ErrAccessRefused means the app doesn't accept the refresh token anymore.
	ErrAccessRefused = errors.New("access refused by the app")
	// ErrRefreshFailed means the app couldn't refresh the access now. It may later.
	ErrRefreshFailed = errors.New("access could not be refreshed")
)
