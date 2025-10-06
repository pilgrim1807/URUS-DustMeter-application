package validationx

import (
	"fmt"
	"testing"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/stretchr/testify/require"
)

type validCase struct {
	name string

	in   interface{}
	rule validation.Rule

	expValid       bool
	expInternalErr string
}

func testValidCases(t *testing.T, cases []validCase, defaultError error, setErrFn func(interface{}, validation.Error) validation.Rule) {
	for _, tc := range cases {
		runTC := func(setErr bool) {
			caseName := fmt.Sprintf("%v (set custom error: %v)", tc.name, setErr)
			t.Run(caseName, func(t *testing.T) {
				r := require.New(t)

				rule := tc.rule
				someErr := validation.NewError("some_code", "some err")
				if setErr {
					rule = setErrFn(tc.rule, someErr)
				}

				err := rule.Validate(tc.in)

				if tc.expInternalErr != "" {
					r.Error(err)
					r.Implements((*validation.InternalError)(nil), err)
					r.Equal(tc.expInternalErr, err.Error())

					return
				}

				if tc.expValid {
					r.NoError(err, "expected no validation error, but got one: %v", err)
				} else {
					r.Error(err, "expected a validation error, but didn't get one")
					if !setErr {
						r.Equal(defaultError, err)
					} else {
						r.Equal(someErr, err)
					}
				}
			})
		}

		runTC(false)
		runTC(true)
	}
}

func mkTime(h, m, s int) time.Time {
	return time.Date(2020, time.September, 2, h, m, s, 0, time.UTC)
}
