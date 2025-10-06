package systemd

import (
	"testing"

	"github.com/stretchr/testify/require"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
)

func TestValidate(t *testing.T) {
	type testCase struct {
		name     string
		in       unitOptions
		expError vtu.ErrorMatcher
	}

	tcs := []testCase{
		{
			name: "empty options",
			in:   unitOptions{},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Name", "validation_required"),
		},
		{
			name: "valid options",
			in: unitOptions{
				Name: "example.service",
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
