package test_utils

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

func TestFieldValidationErrorsMatcher(t *testing.T) {
	cases := []struct {
		name string

		m   ErrorMatcher
		err error

		expErrMsg string
	}{
		{
			name: "matches by field name",

			m:   ExpectFieldValidationErrors().Present("field_a"),
			err: validation.Errors{"field_a": validation.NewError("crap_code", "crap happens")},

			expErrMsg: "",
		},
		{
			name: "matches nested field",

			m: ExpectFieldValidationErrors().Present("nested_stuff.field_a"),
			err: validation.Errors{
				"nested_stuff": validation.Errors{
					"field_a": validation.NewError("crap_code", "crap happens"),
				},
			},

			expErrMsg: "",
		},
		{
			name: "matches by field name (wrong error type)",

			m:   ExpectFieldValidationErrors().Present("field_a"),
			err: errors.New("crap happens"),

			expErrMsg: "Object expected to be of type validation.Errors",
		},
		{
			name: "matches by field name (wrong field error type)",

			m:   ExpectFieldValidationErrors().Present("field_a"),
			err: validation.Errors{"field_a": errors.New("crap happens")},

			expErrMsg: "error for 'field_a' is not ErrorObject",
		},
		{
			name: "matches by field name (no match + extra keys)",

			m:   ExpectFieldValidationErrors().Present("field_a"),
			err: validation.Errors{"field_B": errors.New("crap happens")},

			expErrMsg: "missing key: field_a; present keys: [field_B]",
		},
		{
			name: "matches by field name (extra keys)",

			m: ExpectFieldValidationErrors().Present("field_a"),
			err: validation.Errors{
				"field_a": validation.NewError("crap_code_1", "crap happens"),
				"extra":   validation.NewError("crap_code_1", "crap happens a lot"),
			},

			expErrMsg: "keys are not expected, but present: [extra]",
		},
		{
			name: "matches by field name and code",

			m:   ExpectFieldValidationErrors().PresentWithCode("field_a", "crap_code"),
			err: validation.Errors{"field_a": validation.NewError("crap_code", "crap happens")},

			expErrMsg: "",
		},
		{
			name: "matches by field name and code (no code match)",

			m:   ExpectFieldValidationErrors().PresentWithCode("field_a", "crap_code"),
			err: validation.Errors{"field_a": validation.NewError("crap_code_xx", "crap happens")},

			expErrMsg: "error for 'field_a' has the wrong code",
		},
		{
			name: "multiple fields",

			m: ExpectFieldValidationErrors().
				Present("field_a").
				PresentWithCode("field_b", "crap_code_2"),

			err: validation.Errors{
				"field_a": validation.NewError("crap_code_1", "crap happens"),
				"field_b": validation.NewError("crap_code_2", "crap happens a lot"),
			},

			expErrMsg: "",
		},
		{
			name: "multiple fields (partial match)",

			m: ExpectFieldValidationErrors().
				Present("field_a").
				PresentWithCode("field_b", "crap_code_2"),

			err: validation.Errors{
				"field_a": validation.NewError("crap_code_1", "crap happens"),
			},

			expErrMsg: "missing key: field_b",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				panicd := false

				if perr := recover(); perr != nil {
					if !strings.Contains(perr.(string), tc.expErrMsg) {
						t.Errorf("expected error to contain: '%v', but it didn't\n%v", tc.expErrMsg, perr)
						t.FailNow()
					}
					panicd = true
				}

				if tc.expErrMsg != "" {
					if !panicd {
						t.Errorf("expected to fail but it didn't")
						t.FailNow()
					}
				} else {
					if panicd {
						t.Errorf("expected not to fail but it did")
						t.FailNow()
					}
				}
			}()
			tM := &tMock{}
			tc.m.Match(tM, tc.err)
		})
	}
}

type tMock struct {
	ErrMsg string
	Failed bool
}

var _ TestingT = (*tMock)(nil)

func (m *tMock) Errorf(format string, args ...interface{}) {
	m.ErrMsg = fmt.Sprintf(format, args...)
}

func (m *tMock) FailNow() {
	m.Failed = true
	panic(m.ErrMsg)
}
