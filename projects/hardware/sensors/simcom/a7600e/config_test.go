package sensor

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
				PresentWithCode("port_name", "validation_required"),
		},
		{
			name: "valid config",
			in: Config{
				PortName: "/dev/ttyGSM",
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
