package test_utils

import (
	"testing"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/stretchr/testify/require"
)

// TestCase ...
type TestCase struct {
	Name     string
	In       validation.Validatable
	ExpError ErrorMatcher
}

// RunValidationTests ...
func RunValidationTests(t *testing.T, tcs []TestCase) {
	for _, tc := range tcs {
		t.Run(tc.Name, func(t *testing.T) {
			r := require.New(t)

			err := tc.In.Validate()
			if tc.ExpError == nil {
				r.NoError(err)
			} else {
				r.Error(err)
				tc.ExpError.Match(t, err)
			}
		})
	}
}
