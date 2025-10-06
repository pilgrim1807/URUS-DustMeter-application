package queue

import (
	"fmt"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
)

func TestBackoffCalc(t *testing.T) {
	cases := []struct {
		name string

		calc BackoffCalc

		expBackoffDuration []time.Duration
		expErr             vtu.ErrorMatcher
	}{
		{
			name: "with all params",

			calc: BackoffCalc{
				InitialBackoff:        1 * time.Second,
				NextBackoffMultiplier: 3,
				MaxBackoff:            10 * time.Second,
			},

			expBackoffDuration: []time.Duration{
				0 * time.Second,
				1 * time.Second,
				3 * time.Second,
				9 * time.Second,
				10 * time.Second,
				10 * time.Second,
			},
		},
		{
			name: "bad params (all empty)",

			calc: BackoffCalc{},

			expErr: vtu.ExpectFieldValidationErrors().
				PresentWithCode("InitialBackoff", "validation_required").
				PresentWithCode("MaxBackoff", "validation_required").
				PresentWithCode("NextBackoffMultiplier", "validation_required"),
		},
		{
			name: "bad params (all negative)",

			calc: BackoffCalc{
				InitialBackoff:        -1 * time.Second,
				NextBackoffMultiplier: -3,
				MaxBackoff:            -10 * time.Second,
			},

			expErr: vtu.ExpectFieldValidationErrors().
				PresentWithCode("InitialBackoff", "validation_min_greater_than_required").
				PresentWithCode("NextBackoffMultiplier", "validation_min_greater_equal_than_required").
				PresentWithCode("MaxBackoff", "validation_min_greater_than_required"),
		},
	}

	for _, tc := range cases {
		t.Run(fmt.Sprintf("%v:validation", tc.name), func(t *testing.T) {
			r := require.New(t)
			err := tc.calc.Validate()
			if tc.expErr == nil {
				r.NoError(err)
			} else {
				r.Error(err)
				tc.expErr.Match(t, errors.Cause(err))
			}
		})

		for attempt, expDur := range tc.expBackoffDuration {
			t.Run(fmt.Sprintf("%v:attempt=%v", tc.name, attempt), func(t *testing.T) {
				r := require.New(t)
				res := tc.calc.BackoffDuration(attempt)
				r.Equal(expDur, res)
			})
		}
	}
}

func TestBackoffCalcEdgeCases(t *testing.T) {
	r := require.New(t)

	c := BackoffCalc{
		InitialBackoff:        1*time.Second + 1,
		NextBackoffMultiplier: 3,
		MaxBackoff:            10 * time.Second,
	}
	r.NoError(c.Validate())

	res := c.BackoffDuration(25)
	r.Equal(10*time.Second, res)

	res = c.BackoffDuration(134999)
	r.Equal(10*time.Second, res)

	res = c.BackoffDuration(123123123134)
	r.Equal(10*time.Second, res)

	c = BackoffCalc{
		InitialBackoff:        1*time.Second + 1,
		NextBackoffMultiplier: 3898943984343,
		MaxBackoff:            10 * time.Second,
	}
	r.NoError(c.Validate())

	res = c.BackoffDuration(15)
	r.Equal(10*time.Second, res)
}
