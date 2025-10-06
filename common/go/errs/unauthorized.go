package errs

import "github.com/pkg/errors"

// UnauthorizedError is an error returned primarily by repos when an object expected to exist but it didn't
type UnauthorizedError struct {
	err error
}

var _ error = (*UnauthorizedError)(nil)

// NewUnauthorizedError ...
func NewUnauthorizedError(err error) UnauthorizedError {
	return UnauthorizedError{err}
}

func (r UnauthorizedError) Error() string {
	return r.err.Error()
}

// IsUnauthorizedError checks whether the given error is a Unauthorized error
func IsUnauthorizedError(err error) bool {
	_, is := errors.Cause(err).(UnauthorizedError)
	return is
}
