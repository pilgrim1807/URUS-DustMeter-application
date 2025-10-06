package percent_encoding

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPercentEncode(t *testing.T) {
	type testCase struct {
		name      string
		input     string
		expOutput string
	}

	tcs := []testCase{
		{
			name:      "unicode string",
			input:     "тестовая строка",
			expOutput: "%D1%82%D0%B5%D1%81%D1%82%D0%BE%D0%B2%D0%B0%D1%8F%20%D1%81%D1%82%D1%80%D0%BE%D0%BA%D0%B0",
		},
		{
			name:      "ascii string",
			input:     "ascii string",
			expOutput: "ascii%20string",
		},
		{
			name:      "ascii + unicode string",
			input:     "ascii строка",
			expOutput: "ascii%20%D1%81%D1%82%D1%80%D0%BE%D0%BA%D0%B0",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			s := Encode(tc.input)
			r.Equal(tc.expOutput, s)
		})
	}
}

func TestPercentDecode(t *testing.T) {
	type testCase struct {
		name      string
		input     string
		expOutput string
		expError  error
	}

	tcs := []testCase{
		{
			name:      "unicode string",
			input:     "%D1%82%D0%B5%D1%81%D1%82%D0%BE%D0%B2%D0%B0%D1%8F%20%D1%81%D1%82%D1%80%D0%BE%D0%BA%D0%B0",
			expOutput: "тестовая строка",
		},
		{
			name:      "ascii string",
			input:     "ascii%20string",
			expOutput: "ascii string",
		},
		{
			name:      "ascii + unicode string",
			input:     "ascii%20%D1%81%D1%82%D1%80%D0%BE%D0%BA%D0%B0",
			expOutput: "ascii строка",
		},
		{
			name:     "invalid percent encoded string",
			input:    "blah%1",
			expError: errors.New(`invalid URL escape "%1"`),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			s, err := Decode(tc.input)
			if tc.expError == nil {
				r.NoError(err)
				r.Equal(tc.expOutput, s)
			} else {
				r.Error(err)
				r.Equal(tc.expError.Error(), err.Error())
			}
		})
	}
}
