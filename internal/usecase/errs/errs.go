package errs

import "errors"

var (
	ErrValidation   = errors.New("validation error")
	ErrNotFound     = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrUnauthorized = errors.New("unauthorized")
	ErrHashFailed   = errors.New("hash failed")
	ErrTokenIssueFailed = errors.New("token issue failed")
)
