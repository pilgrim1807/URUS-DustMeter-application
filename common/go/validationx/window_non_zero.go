package validationx

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	th "urus.city/common/go/types/time_helpers"
)

// ErrZeroWindow ...
var ErrZeroWindow = validation.NewError("validation_zero_window", "window has zero size")

// NonZeroWindowRule is a validation rule that check whether window size is zero
type NonZeroWindowRule struct {
	err validation.Error
}

// NonZeroWindow is an NonZeroWindowRule's constructor
func NonZeroWindow() NonZeroWindowRule {
	return NonZeroWindowRule{
		err: ErrZeroWindow,
	}
}

// Validate implements validation.Rule interface
func (r NonZeroWindowRule) Validate(x interface{}) error {
	v, isNil := indirect(x)

	if isNil {
		return validation.NewInternalError(fmt.Errorf("can't validate window zeroness of a nil"))
	}

	w, ok := v.(th.Window)
	if !ok {
		return validation.NewInternalError(fmt.Errorf("can't validate window zeroness of an object of type %T", v))
	}

	if w.Size == 0 {
		return r.err
	}

	return nil
}

// ErrorObject sets the error struct for the rule.
func (r NonZeroWindowRule) ErrorObject(err validation.Error) NonZeroWindowRule {
	r.err = err
	return r
}
