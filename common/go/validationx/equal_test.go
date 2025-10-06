package validationx

import (
	"testing"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	"urus.city/common/go/ptr"
	th "urus.city/common/go/types/time_helpers"
)

func TestEqual(t *testing.T) {
	cases := []validCase{
		{
			name: "equal primitives",

			in:   123,
			rule: Equal(123),

			expValid: true,
		},
		{
			name: "inequal primitives",

			in:   123,
			rule: Equal(124),

			expValid: false,
		},
		{
			name: "equal primitives (by ptr)",

			in:   ptr.Int(123),
			rule: Equal(ptr.Int(123)),

			expValid: true,
		},
		{
			name: "inequal primitives (by ptr)",

			in:   ptr.Int(123),
			rule: Equal(ptr.Int(124)),

			expValid: false,
		},
		{
			name: "nils",

			in:   nil,
			rule: Equal(nil),

			expValid: true,
		},
		//
		// special cases
		//
		// time.Time
		//
		{
			name: "equal time.Time's",

			in:   mkTime(10, 30, 0).In(time.UTC),
			rule: Equal(mkTime(10, 30, 0).In(time.FixedZone("MSK", 3*3600))),

			expValid: true,
		},
		{
			name: "inequal time.Time's",

			in:   mkTime(10, 30, 0).In(time.UTC),
			rule: Equal(mkTime(10, 30, 1).In(time.FixedZone("MSK", 3*3600))),

			expValid: false,
		},
		{
			name: "equal time.Time's (by ptr)",

			in:   ptr.Time(mkTime(10, 30, 0).In(time.UTC)),
			rule: Equal(ptr.Time(mkTime(10, 30, 0).In(time.FixedZone("MSK", 3*3600)))),

			expValid: true,
		},
		{
			name: "inequal time.Time's (by ptr)",

			in:   ptr.Time(mkTime(10, 30, 0).In(time.UTC)),
			rule: Equal(ptr.Time(mkTime(10, 30, 1).In(time.FixedZone("MSK", 3*3600)))),

			expValid: false,
		},
		{
			name: "equal time.Time-typed nils",

			in:   (*time.Time)(nil),
			rule: Equal((*time.Time)(nil)),

			expValid: true,
		},
		//
		// th.TimeInterval
		///
		{
			name: "equal th.TimeInterval's",

			in: th.NewRightOpenInterval(
				mkTime(10, 30, 0).In(time.UTC),
				mkTime(10, 31, 0).In(time.UTC),
			),
			rule: Equal(th.NewRightOpenInterval(
				mkTime(10, 30, 0).In(time.UTC),
				mkTime(10, 31, 0).In(time.FixedZone("MSK", 3*3600)),
			)),

			expValid: true,
		},
		{
			name: "inequal th.TimeInterval's",

			in: th.NewRightOpenInterval(
				mkTime(10, 30, 0).In(time.UTC),
				mkTime(10, 31, 0).In(time.UTC),
			),
			rule: Equal(th.NewRightOpenInterval(
				mkTime(10, 30, 0).In(time.UTC),
				mkTime(10, 31, 1).In(time.FixedZone("MSK", 3*3600)),
			)),
			expValid: false,
		},
		{
			name: "equal th.TimeInterval's (by ptr)",

			in: ptr.TimeInterval(th.NewRightOpenInterval(
				mkTime(10, 30, 0).In(time.UTC),
				mkTime(10, 31, 0).In(time.UTC),
			)),
			rule: Equal(ptr.TimeInterval(th.NewRightOpenInterval(
				mkTime(10, 30, 0).In(time.UTC),
				mkTime(10, 31, 0).In(time.FixedZone("MSK", 3*3600)),
			))),

			expValid: true,
		},
		{
			name: "inequal th.TimeInterval's (by ptr)",

			in: ptr.TimeInterval(th.NewRightOpenInterval(
				mkTime(10, 30, 0).In(time.UTC),
				mkTime(10, 31, 0).In(time.UTC),
			)),
			rule: Equal(ptr.TimeInterval(th.NewRightOpenInterval(
				mkTime(10, 30, 0).In(time.UTC),
				mkTime(10, 31, 1).In(time.FixedZone("MSK", 3*3600)),
			))),

			expValid: false,
		},
		{
			name: "equal th.TimeInterval-typed nils",

			in:   (*th.TimeInterval)(nil),
			rule: Equal((*th.TimeInterval)(nil)),

			expValid: true,
		},
	}

	setErrFn := func(r interface{}, err validation.Error) validation.Rule {
		return r.(EqualRule).ErrorObject(err)
	}

	testValidCases(t, cases, ErrNotEqual, setErrFn)
}
