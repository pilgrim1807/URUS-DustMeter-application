package errs

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
)

// IsValidationErrors checks whether the given error is a validation errors set
func IsValidationErrors(err error) bool {
	_, is := errors.Cause(err).(validation.Errors)
	return is
}
