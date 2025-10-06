package validationx

import (
	"reflect"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	th "urus.city/common/go/types/time_helpers"
)

var (
	// ErrNotEqual ...
	ErrNotEqual = validation.NewError("validation_not_equal", "doesn't have expected value")
)

// EqualRule is a validation rule than checks that the object is equal to some expected value.
// - it doesn't ignore nil values (like validation.In() does)
// - it has special cases for time.Time and th.TimeInterval
type EqualRule struct {
	val interface{}
	err validation.Error
}

var _ validation.Rule = (*EqualRule)(nil)

// Equal is an EqualRule's constructor
func Equal(val interface{}) EqualRule {
	return EqualRule{
		val: val,
		err: ErrNotEqual,
	}
}

// Validate implements validation.Rule interface
func (r EqualRule) Validate(x interface{}) error {
	// NB: special case for time.Time
	// could be done better

	tmExp, ok1 := r.val.(time.Time)
	tmX, ok2 := x.(time.Time)

	if ok1 && ok2 {
		if !tmX.Equal(tmExp) {
			return r.err
		}
		return nil
	}

	tmPtrExp, ok1 := r.val.(*time.Time)
	tmPtrX, ok2 := x.(*time.Time)

	if ok1 && ok2 && tmPtrExp != nil && tmPtrX != nil {
		if !tmPtrX.Equal(*tmPtrExp) {
			return r.err
		}
		return nil
	}

	// NB: special case for th.TimeInterval
	// could be done better
	tiExp, ok1 := r.val.(th.TimeInterval)
	tiX, ok2 := x.(th.TimeInterval)

	if ok1 && ok2 {
		if !tiX.Equal(tiExp) {
			return r.err
		}
		return nil
	}

	tiPtrExp, ok1 := r.val.(*th.TimeInterval)
	tiPtrX, ok2 := x.(*th.TimeInterval)

	if ok1 && ok2 && tiPtrExp != nil && tiPtrX != nil {
		if !tiPtrX.Equal(*tiPtrExp) {
			return r.err
		}
		return nil
	}

	if !reflect.DeepEqual(x, r.val) {
		return r.err
	}

	return nil
}

// ErrorObject sets the error struct for the rule.
func (r EqualRule) ErrorObject(err validation.Error) EqualRule {
	r.err = err
	return r
}
