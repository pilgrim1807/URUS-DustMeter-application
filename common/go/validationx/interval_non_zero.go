package validationx

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	th "urus.city/common/go/types/time_helpers"
)

var (
	// ErrZeroInterval ...
	ErrZeroInterval = validation.NewError("validation_zero_interval", "interval is zero")
)

// NonZeroIntervalRule is a validation rule that check whether interval is zero
type NonZeroIntervalRule struct {
	err validation.Error
}

// NonZeroInterval is an NonZeroIntervalRule's constructor
func NonZeroInterval() NonZeroIntervalRule {
	return NonZeroIntervalRule{
		err: ErrZeroInterval,
	}
}

// Validate implements validation.Rule interface
func (r NonZeroIntervalRule) Validate(x interface{}) error {
	v, isNil := indirect(x)

	if isNil {
		return validation.NewInternalError(fmt.Errorf("can't validate interval zeroness of a nil"))
	}

	ti, ok := v.(th.TimeInterval)
	if !ok {
		return validation.NewInternalError(fmt.Errorf("can't validate interval zeroness of an object of type %T", v))
	}

	// NB: could be done better
	if ti.Start.IsZero() && ti.End.IsZero() {
		return r.err
	}

	return nil
}

// ErrorObject sets the error struct for the rule.
func (r NonZeroIntervalRule) ErrorObject(err validation.Error) NonZeroIntervalRule {
	r.err = err
	return r
}
