package grpcweb

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAllowOrigins(t *testing.T) {
	type testCase struct {
		name                string
		index               OriginIndex
		host                string
		expAllowOriginValue string
	}

	tcs := []testCase{
		{
			name:                "wildcard",
			index:               makeOriginIndex([]string{"*"}),
			host:                "test-host",
			expAllowOriginValue: "test-host",
		},
		{
			name:                "exact host match",
			index:               makeOriginIndex([]string{"test-host"}),
			host:                "test-host",
			expAllowOriginValue: "test-host",
		},
		{
			name:                "no host match",
			index:               makeOriginIndex([]string{"test-host"}),
			host:                "another-host",
			expAllowOriginValue: "",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			v := getOriginValue(tc.index, tc.host)
			r.Equal(tc.expAllowOriginValue, v)
		})
	}
}
