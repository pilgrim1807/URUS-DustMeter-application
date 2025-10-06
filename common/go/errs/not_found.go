package errs

import "github.com/pkg/errors"

// NotFoundError is an error returned primarily by repos when an object expected to exist but it didn't
type NotFoundError struct {
	err error
}

var _ error = (*NotFoundError)(nil)

// NewNotFoundError ...
func NewNotFoundError(err error) NotFoundError {
	return NotFoundError{err}
}

func (r NotFoundError) Error() string {
	return r.err.Error()
}

// IsNotFoundError checks whether the given error is a NotFound error
func IsNotFoundError(err error) bool {
	_, is := errors.Cause(err).(NotFoundError)
	return is
}
