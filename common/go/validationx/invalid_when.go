package validationx

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// InvalidWhenRule is a validation rule that always results in an error when
// the condition is true.
type InvalidWhenRule struct {
	cond bool
	err validation.Error
}

// InvalidWhen is an InvalidWhenRule's constructor.
func InvalidWhen(cond bool, err validation.Error) InvalidWhenRule {
	return InvalidWhenRule{
		cond: cond,
		err: err,
	}
}

// Validate implements validation.Rule interface.
func (r InvalidWhenRule) Validate(_ any) error {
	if r.cond {
		return r.err
	}

	return nil
}
