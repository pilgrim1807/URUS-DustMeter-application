package sha256

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSHA256(t *testing.T) {
	r := require.New(t)

	type testCase struct {
		name   string
		in     string
		expOut string
	}

	tcs := []testCase{
		{
			name:   "empty string",
			in:     "",
			expOut: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name:   "test-string",
			in:     "test-string",
			expOut: "ffe65f1d98fafedea3514adc956c8ada5980c6c5d2552fd61f48401aefd5c00e",
		},
		{
			name:   "test-string with line break",
			in:     "test-string\n",
			expOut: "3315211319722a30434009c6c1f6a894c2834811364b420400b8d524ef8eb2ae",
		},
	}

	for _, tc := range tcs {
		r.Equal(tc.expOut, New(tc.in).String())
	}
}
