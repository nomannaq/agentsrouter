package catalog

import "errors"

var (
	ErrInvalidArgs = errors.New("catalog: invalid arguments")
	ErrUnpriceable = errors.New("catalog: unpriceable")
)
