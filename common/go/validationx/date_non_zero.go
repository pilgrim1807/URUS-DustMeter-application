package validationx

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"urus.city/common/go/types/civil"
)

var (
	// ErrZeroDate ...
	ErrZeroDate = validation.NewError("validation_zero_date", "date is zero")
)

// NonZeroDateRule is a validation rule that check whether date is zero
type NonZeroDateRule struct {
	err validation.Error
}

// NonZeroDate is an NonZeroDateRule's constructor
func NonZeroDate() NonZeroDateRule {
	return NonZeroDateRule{
		err: ErrZeroDate,
	}
}

// Validate implements validation.Rule interface
func (r NonZeroDateRule) Validate(x interface{}) error {
	v, isNil := indirect(x)

	if isNil {
		return validation.NewInternalError(fmt.Errorf("can't validate date zeroness of a nil"))
	}

	d, ok := v.(civil.Date)
	if !ok {
		return validation.NewInternalError(fmt.Errorf("can't validate date zeroness of an object of type %T", v))
	}

	if d.IsZero() {
		return r.err
	}

	return nil
}

// ErrorObject sets the error struct for the rule.
func (r NonZeroDateRule) ErrorObject(err validation.Error) NonZeroDateRule {
	r.err = err
	return r
}
