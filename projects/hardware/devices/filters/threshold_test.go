package filters

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/engine/data"
)

func TestThresholdConfig(t *testing.T) {
	tcs := []vtu.TestCase{
		{
			Name: "valid",
			In: &ThresholdConfig{
				Min: 0,
				Max: 10,
			},
		},
		{
			Name: "min and max are equal",
			In: &ThresholdConfig{
				Min: 10,
				Max: 10,
			},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Min", "validation_max_less_than_required").
				PresentWithCode("Max", "validation_min_greater_than_required"),
		},
		{
			Name: "min and max swapped",
			In: &ThresholdConfig{
				Min: 10,
				Max: 0,
			},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Min", "validation_max_less_than_required"),
		},
	}

	vtu.RunValidationTests(t, tcs)
}

func TestThresholdFiliterConfig(t *testing.T) {
	tcs := []vtu.TestCase{
		{
			Name: "valid config",
			In: ThresholdFilterConfig{
				"blah": ThresholdConfig{
					Min: 0,
					Max: 10,
				},
			},
		},
		{
			Name: "invalid config",
			In: ThresholdFilterConfig{
				"blah": ThresholdConfig{
					Min: 0,
					Max: 10,
				},
				"blah blah": ThresholdConfig{
					10,
					0,
				},
			},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("blah blah.Min", "validation_max_less_than_required"),
		},
	}

	vtu.RunValidationTests(t, tcs)
}

func TestFilter(t *testing.T) {
	type testCase struct {
		name       string
		cfg        ThresholdFilterConfig
		in         data.Values
		expOutGood data.Values
		expOutBad  data.Values
		expErr     error
	}

	tcs := []testCase{
		{
			name: "everithing is within range",
			cfg: ThresholdFilterConfig{
				"ch1": ThresholdConfig{
					Min: 0,
					Max: 10,
				},
			},
			in: data.Values{
				"ch1": 5,
				"ch2": 10,
			},
			expOutGood: data.Values{
				"ch1": 5,
				"ch2": 10,
			},
			expOutBad: data.Values{},
		},
		{
			name: "some data out of range",
			cfg: ThresholdFilterConfig{
				"ch1": ThresholdConfig{
					Min: 0,
					Max: 10,
				},
			},
			in: data.Values{
				"ch1": 100,
				"ch2": 10,
			},
			expOutGood: data.Values{
				"ch2": 10,
			},
			expOutBad: data.Values{
				"ch1": 100,
			},
		},
		{
			name: "invalid config",
			cfg: ThresholdFilterConfig{
				"ch1": ThresholdConfig{
					Min: 10,
					Max: 0,
				},
			},
			expErr: errors.New("invalid filter config"),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			filter, err := NewThresholdFilter(tc.cfg)
			if tc.expErr == nil {
				r.NoError(err)
			} else {
				r.ErrorContains(err, tc.expErr.Error())
				return
			}

			good, bad := filter.Process(tc.in)
			r.Equal(tc.expOutGood, good)
			r.Equal(tc.expOutBad, bad)
		})
	}
}
