package adc

import (
	"strconv"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestAll(t *testing.T) {
	cases := []struct {
		name        string
		input       string
		channel     int
		expVoltage  float64
		expErr      error
		expValueErr error
	}{
		{
			name:       "a-ok",
			input:      "a1-volt",
			channel:    0,
			expVoltage: 5098.9312062589995,
		},
		{
			name:    "invalid input",
			input:   "blah",
			channel: 0,
			expErr:  errors.New("input `blah` not found, available inputs are: [a1-volt invalid-value]"),
		},
		{
			name:    "invalid channel",
			input:   "a1-volt",
			channel: 1,
			expErr:  errors.New("invalid channel"),
		},
		{
			name:        "invalid value",
			input:       "invalid-value",
			channel:     0,
			expValueErr: strconv.ErrSyntax,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			input, err := newWithSysfsRoot("testdata", tc.input, tc.channel)
			if tc.expErr == nil {
				r.NoError(err)
			} else {
				r.ErrorContains(err, tc.expErr.Error())
				return
			}

			val, err := input.Value()
			if tc.expValueErr == nil {
				r.NoError(err)
				r.Equal(tc.expVoltage, val)
			} else {
				r.ErrorContains(err, tc.expValueErr.Error())
			}
		})
	}
}
