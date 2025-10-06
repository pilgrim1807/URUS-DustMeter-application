package errs

import "github.com/pkg/errors"

// ConstraintError returns when trying to create/update one or more entities and
// one or more of their constraints failed. For example, violation of edge or
// field uniqueness.
type ConstraintError struct {
	err error
}

var _ error = (*ConstraintError)(nil)

// NewConstraintError ...
func NewConstraintError(err error) ConstraintError {
	return ConstraintError{err}
}

func (r ConstraintError) Error() string {
	return r.err.Error()
}

// IsConstraintError returns a boolean indicating whether the error is a constraint failure.
func IsConstraintError(err error) bool {
	_, is := errors.Cause(err).(ConstraintError)
	return is
}
