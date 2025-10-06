package gcs

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSanitizePath(t *testing.T) {
	type testCase struct {
		in, expOut string
	}

	tcs := []testCase{
		{
			in:     "testpath.txt",
			expOut: "testpath.txt",
		},
		{
			in:     "/testpath.txt",
			expOut: "testpath.txt",
		},
		{
			in:     "/test/path.txt",
			expOut: "test/path.txt",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.in, func(t *testing.T) {
			r := require.New(t)

			res := sanitizePath(tc.in)
			r.Equal(tc.expOut, res)
		})
	}
}
