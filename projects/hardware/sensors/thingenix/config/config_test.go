package config

import (
	"io/ioutil"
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
			name: "Errors in config",
			in:   Config{},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("port_name", "validation_required").
				PresentWithCode("format", "validation_required"),
		},
		{
			name: "No errors in config",
			in: Config{
				PortName: "/dev/ttyRS485-1",
				Format:   FormatPPMAndMgM3,
			},
			expError: nil,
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

func TestParsingFromJSON(t *testing.T) {
	type testCase struct {
		name string
		in   string
		out  Config
	}

	tcs := testCase{
		name: "valid case",
		in:   "testdata/testConfig.json",
		out: Config{
			PortName: "/dev/ttyRS485-1",
			Format:   FormatPPMAndMgM3,
		},
	}

	r := require.New(t)

	rawJSON, err := ioutil.ReadFile(tcs.in)
	r.NoError(err)

	out, err := NewFromJSON(rawJSON)
	r.NoError(err)
	r.Equal(tcs.out, out)
}
