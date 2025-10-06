package validationx

import (
	"testing"

	"urus.city/common/go/ptr"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	th "urus.city/common/go/types/time_helpers"
)

func TestNonZeroInterval(t *testing.T) {
	cases := []validCase{
		{
			name: "non zero interval",

			in:   th.NewClosedInterval(mkTime(11, 15, 0), mkTime(11, 15, 0)),
			rule: NonZeroInterval(),

			expValid: true,
		},
		{
			name: "zero interval",

			in:   th.TimeInterval{},
			rule: NonZeroInterval(),

			expValid: false,
		},
		{
			name: "non zero interval (by ptr)",

			in:   ptr.TimeInterval(th.NewClosedInterval(mkTime(11, 15, 0), mkTime(11, 15, 0))),
			rule: NonZeroInterval(),

			expValid: true,
		},
		{
			name: "zero interval (by ptr)",

			in:   ptr.TimeInterval(th.TimeInterval{}),
			rule: NonZeroInterval(),

			expValid: false,
		},
		{
			name: "non-interval type",

			in:   123,
			rule: NonZeroInterval(),

			expInternalErr: "can't validate interval zeroness of an object of type int",
		},
		{
			name: "typed nil",

			in:   (*th.TimeInterval)(nil),
			rule: NonZeroInterval(),

			expInternalErr: "can't validate interval zeroness of a nil",
		},
		{
			name: "untyped nil",

			in:   nil,
			rule: NonZeroInterval(),

			expInternalErr: "can't validate interval zeroness of a nil",
		},
	}

	setErrFn := func(r interface{}, err validation.Error) validation.Rule {
		return r.(NonZeroIntervalRule).ErrorObject(err)
	}

	testValidCases(t, cases, ErrZeroInterval, setErrFn)
}
