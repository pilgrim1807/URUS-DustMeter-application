package time_helpers

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidate(t *testing.T) {
	cases := []struct {
		name string

		ti TimeInterval

		expErr string
	}{
		{
			name: "regular case",

			ti: TimeInterval{
				IsLeftOpen:  true,
				IsRightOpen: false,

				Start: mkTime(10, 10, 0),
				End:   mkTime(10, 11, 0),
			},

			expErr: "",
		},
		{
			name: "end is before start",

			ti: TimeInterval{
				IsLeftOpen:  true,
				IsRightOpen: false,

				Start: mkTime(10, 11, 0),
				End:   mkTime(10, 10, 0),
			},

			expErr: "interval's start can't be greater than its end",
		},
		{
			name: "end is equal to start",

			ti: TimeInterval{
				IsLeftOpen:  false,
				IsRightOpen: false,

				Start: mkTime(10, 10, 0),
				End:   mkTime(10, 10, 0),
			},

			expErr: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			err := tc.ti.Validate()

			if tc.expErr != "" {
				r.Error(err)
				r.Equal(tc.expErr, err.Error())
			} else {
				r.NoError(err)
			}
		})
	}
}
