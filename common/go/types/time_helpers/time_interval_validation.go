package time_helpers

import validation "github.com/go-ozzo/ozzo-validation/v4"

var (
	_ validation.Validatable = (*TimeInterval)(nil)
)

// Validate method implements validation.Validatable interface
// TODO: add more checks?
func (ti TimeInterval) Validate() error {
	if ti.Start.After(ti.End) {
		return validation.NewError("validation_interval_invalid", "interval's start can't be greater than its end")
	}

	return nil
}
