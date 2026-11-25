package local_err

import "errors"

var (
	ErrNotFound                   = errors.New("not found")
	ErrInternalServerError        = errors.New("internal server error")
	ErrForbiddenInternalOperation = errors.New("forbidden")
)
