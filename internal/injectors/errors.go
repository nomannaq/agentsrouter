package injectors

import "errors"

var (
	// ErrWrongOrigin: the request isn't for the provider's https origin.
	ErrWrongOrigin = errors.New("request is not for the provider's origin")
	// ErrBadSecret: the key is empty, too long, or has spaces or control characters.
	ErrBadSecret = errors.New("unusable secret")
	// ErrBadQuery: the request's query can't be parsed, so it can't be rebuilt faithfully.
	ErrBadQuery = errors.New("unparsable query")
	// ErrParamTaken: the query already carries the key's parameter.
	ErrParamTaken = errors.New("query already has the key parameter")
	// ErrUnknownAuth: the provider's auth type isn't one we can apply.
	ErrUnknownAuth = errors.New("unknown auth type")
)
