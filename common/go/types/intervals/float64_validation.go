package intervals

import (
	"math"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var (
	_ validation.Validatable = (*Float64Interval)(nil)
)

// Validate method implements validation.Validatable interface
// TODO: add more checks?
func (fi Float64Interval) Validate() error {
	if fi.Start > fi.End {
		return validation.NewError("validation_interval_invalid", "interval's start can't be greater than its end")
	}

	if math.IsInf(fi.Start, 1) {
		return validation.NewError("validation_interval_invalid", "only negative infitity is allowed on the left bound")
	}

	if math.IsInf(fi.End, -1) {
		return validation.NewError("validation_interval_invalid", "only positive infitity is allowed on the right bound")
	}

	if math.IsInf(fi.Start, -1) && !fi.IsLeftOpen {
		return validation.NewError("validation_interval_invalid", "left-infinite interval should be left-open")
	}

	if math.IsInf(fi.End, 1) && !fi.IsRightOpen {
		return validation.NewError("validation_interval_invalid", "right-infinite interval should be right-open")
	}

	return nil
}
