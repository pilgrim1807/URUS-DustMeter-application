package static

import (
	"testing"

	"github.com/stretchr/testify/require"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
)

func TestConfigValidation(t *testing.T) {
	type testCase struct {
		name     string
		in       Config
		expError vtu.ErrorMatcher
	}

	tcs := []testCase{
		{
			name: "empty config",
			in:   Config{},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("latitude", "validation_required").
				PresentWithCode("longitude", "validation_required"),
		},
		{
			name: "invalid latitude",
			in: Config{
				Latitude:  91.0,
				Longitude: 181.0,
			},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("latitude", "validation_max_less_equal_than_required").
				PresentWithCode("longitude", "validation_max_less_equal_than_required"),
		},
		{
			name: "valid config",
			in: Config{
				Latitude:  12.13,
				Longitude: 34.55,
			},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			err := tc.in.Validate()
			if tc.expError == nil {
				r.NoError(err)
			} else {
				r.Error(err)
				tc.expError.Match(t, err)
			}
		})
	}
}
