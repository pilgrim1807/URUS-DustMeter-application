package intervals

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidate(t *testing.T) {
	cases := []struct {
		name string

		fi Float64Interval

		expErr string
	}{
		{
			name: "regular case",

			fi: Float64Interval{
				IsLeftOpen:  true,
				IsRightOpen: false,

				Start: 1.0,
				End:   5.0,
			},

			expErr: "",
		},
		{
			name: "end is before start",

			fi: Float64Interval{
				IsLeftOpen:  true,
				IsRightOpen: false,

				Start: 5.0,
				End:   1.0,
			},

			expErr: "interval's start can't be greater than its end",
		},
		{
			name: "end is equal to start",

			fi: Float64Interval{
				IsLeftOpen:  false,
				IsRightOpen: false,

				Start: 1.0,
				End:   1.0,
			},

			expErr: "",
		},
		{
			name: "only negative infitity is allowed on the left bound",

			fi: Float64Interval{
				IsLeftOpen:  true,
				IsRightOpen: true,

				Start: math.Inf(1),
				End:   math.Inf(1),
			},

			expErr: "only negative infitity is allowed on the left bound",
		},
		{
			name: "only positive infitity is allowed on the right bound",

			fi: Float64Interval{
				IsLeftOpen:  true,
				IsRightOpen: true,

				Start: math.Inf(-1),
				End:   math.Inf(-1),
			},

			expErr: "only positive infitity is allowed on the right bound",
		},
		{
			name: "left-infinite should be left-open",

			fi: Float64Interval{
				IsLeftOpen:  false,
				IsRightOpen: false,

				Start: math.Inf(-1),
				End:   1.0,
			},

			expErr: "left-infinite interval should be left-open",
		},
		{
			name: "right-infinite should be right-open",

			fi: Float64Interval{
				IsLeftOpen:  false,
				IsRightOpen: false,

				Start: 0.0,
				End:   math.Inf(1),
			},

			expErr: "right-infinite interval should be right-open",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			err := tc.fi.Validate()

			if tc.expErr != "" {
				r.Error(err)
				r.Equal(tc.expErr, err.Error())
			} else {
				r.NoError(err)
			}
		})
	}
}
