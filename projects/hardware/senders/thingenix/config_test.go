package thingenix

import (
	"testing"

	"github.com/stretchr/testify/require"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
)

func TestConfig(t *testing.T) {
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
				PresentWithCode("endpoint", "validation_required").
				PresentWithCode("token", "validation_required").
				PresentWithCode("device_external_id", "validation_required").
				PresentWithCode("context", "validation_required"),
		},
		{
			name: "invalid endpoint",
			in: Config{
				Endpoint:    "blah",
				Token:       "XXXXXXX",
				DeviceExtID: "testdeviceid",
				Context:     "testcontext",
			},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("endpoint", "validation_is_url"),
		},
		{
			name: "valid config",
			in: Config{
				Endpoint:    "https://example.com",
				Token:       "XXXXXXX",
				DeviceExtID: "testdeviceid",
				Context:     "testcontext",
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
