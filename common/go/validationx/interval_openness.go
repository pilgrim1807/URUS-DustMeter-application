package validationx

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	th "urus.city/common/go/types/time_helpers"
)

// ErrOpennessInvalid ...
var ErrOpennessInvalid = validation.NewError("validation_openness_invalid", "interval is not of the required shape")

// OpennessRule is a validation rule that checks whethe interval has required openness
type OpennessRule struct {
	left, right bool
	err         error
}

// Openness is an OpennessRule's constructor
func Openness(left, right bool) OpennessRule {
	return OpennessRule{
		left:  left,
		right: right,
		err:   ErrOpennessInvalid,
	}
}

// Validate implements validation.Rule interface
func (r OpennessRule) Validate(x interface{}) error {
	v, isNil := indirect(x)

	if isNil {
		return validation.NewInternalError(fmt.Errorf("can't validate interval openness of a nil"))
	}

	ti, ok := v.(th.TimeInterval)
	if !ok {
		return validation.NewInternalError(fmt.Errorf("can't validate interval openness of an object of type %T", v))
	}

	if ti.IsLeftOpen != r.left || ti.IsRightOpen != r.right {
		return r.err
	}

	return nil
}

// ErrorObject sets the error struct for the rule.
func (r OpennessRule) ErrorObject(err validation.Error) OpennessRule {
	r.err = err
	return r
}
