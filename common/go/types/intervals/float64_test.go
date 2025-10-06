package intervals

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIncludes(t *testing.T) {
	cases := []struct {
		name string

		intvl Float64Interval
		val   float64

		expRes bool
	}{
		{
			name: "somewhere in the middle – '()'",

			intvl: Float64Interval{
				Start:       100,
				End:         200,
				IsLeftOpen:  true,
				IsRightOpen: true,
			},

			val:    150,
			expRes: true,
		},
		{
			name: "somewhere outside – '()'",

			intvl: Float64Interval{
				Start:       100,
				End:         200,
				IsLeftOpen:  true,
				IsRightOpen: true,
			},

			val:    50,
			expRes: false,
		},
		{
			name: "on the left border – '()'",

			intvl: Float64Interval{
				Start:       100,
				End:         200,
				IsLeftOpen:  true,
				IsRightOpen: true,
			},

			val:    100,
			expRes: false,
		},
		{
			name: "on the right border – '()'",

			intvl: Float64Interval{
				Start:       100,
				End:         200,
				IsLeftOpen:  true,
				IsRightOpen: true,
			},

			val:    200,
			expRes: false,
		},
		{
			name: "on the left border – '[]'",

			intvl: Float64Interval{
				Start:       100,
				End:         200,
				IsLeftOpen:  false,
				IsRightOpen: false,
			},

			val:    100,
			expRes: true,
		},
		{
			name: "on the right border – '[]'",

			intvl: Float64Interval{
				Start:       100,
				End:         200,
				IsLeftOpen:  false,
				IsRightOpen: false,
			},

			val:    200,
			expRes: true,
		},
		{
			name: "infinite right – '[)'",

			intvl: Float64Interval{
				Start:       100,
				End:         math.Inf(1),
				IsLeftOpen:  false,
				IsRightOpen: true,
			},

			val:    200000,
			expRes: true,
		},
		{
			name: "infinite left – '(]'",

			intvl: Float64Interval{
				Start:       math.Inf(-1),
				End:         200,
				IsLeftOpen:  false,
				IsRightOpen: true,
			},

			val:    -200000,
			expRes: true,
		},
		{
			name: "empty – 0",

			intvl: NewEmptyFloat64Interval(),

			val:    0,
			expRes: false,
		},
		{
			name: "empty – 1000",

			intvl: NewEmptyFloat64Interval(),

			val:    0,
			expRes: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			r.Equal(tc.expRes, tc.intvl.Includes(tc.val))
		})
	}
}

func TestIsEmpty(t *testing.T) {
	cases := []struct {
		name string

		intvl Float64Interval

		expRes bool
	}{
		{
			name: "empty",

			intvl: NewEmptyFloat64Interval(),

			expRes: true,
		},
		{
			name: "(1,1)",

			intvl: Float64Interval{
				Start:       1,
				End:         1,
				IsLeftOpen:  true,
				IsRightOpen: true,
			},

			expRes: true,
		},
		{
			name: "[1,1)",

			intvl: Float64Interval{
				Start:       1,
				End:         1,
				IsLeftOpen:  false,
				IsRightOpen: true,
			},

			expRes: true,
		},
		{
			name: "(1,1]",

			intvl: Float64Interval{
				Start:       1,
				End:         1,
				IsLeftOpen:  true,
				IsRightOpen: false,
			},

			expRes: true,
		},
		{
			name: "[1,1]",

			intvl: Float64Interval{
				Start:       1,
				End:         1,
				IsLeftOpen:  false,
				IsRightOpen: false,
			},

			expRes: false,
		},
		{
			name: "(1,2)",

			intvl: Float64Interval{
				Start:       1,
				End:         2,
				IsLeftOpen:  true,
				IsRightOpen: true,
			},

			expRes: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			r.Equal(tc.expRes, tc.intvl.IsEmpty())
		})
	}
}

func TestSerDe(t *testing.T) {
	cases := []struct {
		name string

		in       string
		expIntvl Float64Interval
		expErr   bool
	}{
		{
			name: "() interval",

			in: "(-177.03,568000)",

			expIntvl: Float64Interval{
				Start:       -177.03,
				End:         568e3,
				IsLeftOpen:  true,
				IsRightOpen: true,
			},
		},
		{
			name: "[] interval",

			in: "[-177.03,568000]",

			expIntvl: Float64Interval{
				Start:       -177.03,
				End:         568e3,
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
		},
		{
			name: "[) interval",

			in: "[-177.03,568000)",

			expIntvl: Float64Interval{
				Start:       -177.03,
				End:         568e3,
				IsLeftOpen:  false,
				IsRightOpen: true,
			},
		},
		{
			name: "(] interval",

			in: "(-177.03,568000]",

			expIntvl: Float64Interval{
				Start:       -177.03,
				End:         568e3,
				IsLeftOpen:  true,
				IsRightOpen: false,
			},
		},
		{
			name: "parse error",

			in: "[-177.03 568000]",

			expErr: true,
		},
		{
			name: "() interval (infinite bounds)",

			in: "(-Inf,+Inf)",

			expIntvl: Float64Interval{
				Start:       math.Inf(-1),
				End:         math.Inf(1),
				IsLeftOpen:  true,
				IsRightOpen: true,
			},
		},
		{
			name: "empty",

			in: "empty",

			expIntvl: NewEmptyFloat64Interval(),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			fi := Float64Interval{}
			err := fi.Parse(tc.in)

			if tc.expErr {
				r.Error(err)
			} else {
				r.NoError(err)
				r.Equal(tc.expIntvl, fi)

				str := fi.Serialize()
				r.Equal(tc.in, str)
			}
		})
	}
}

func TestJsonSerDe(t *testing.T) {
	cases := []struct {
		name string

		in       string
		expIntvl Float64Interval
		expErr   bool
	}{
		{
			name: "(] interval",

			in: `{
				"start": -177.03,
				"end": 568000,
				"is_left_open": true,
				"is_right_open": false
			}`,

			expIntvl: Float64Interval{
				Start:       -177.03,
				End:         568e3,
				IsLeftOpen:  true,
				IsRightOpen: false,
			},
		},
		{
			name: "() interval (infinite bounds: opposite infinities)",

			in: `{
				"start": 0,
				"end": 0,
				"is_left_open": true,
				"is_right_open": true,
				"is_left_infinite": -1,
				"is_right_infinite": 1
			}`,

			expIntvl: Float64Interval{
				Start:       math.Inf(-1),
				End:         math.Inf(1),
				IsLeftOpen:  true,
				IsRightOpen: true,
			},
		},
		{
			name: "() interval (infinite bounds: same +infinities)",

			in: `{
				"start": 0,
				"end": 0,
				"is_left_open": true,
				"is_right_open": true,
				"is_left_infinite": 1,
				"is_right_infinite": 1
			}`,

			expIntvl: Float64Interval{
				Start:       math.Inf(1),
				End:         math.Inf(1),
				IsLeftOpen:  true,
				IsRightOpen: true,
			},
		},
		{
			name: "() interval (infinite bounds: same -infinities)",

			in: `{
				"start": 0,
				"end": 0,
				"is_left_open": true,
				"is_right_open": true,
				"is_left_infinite": -1,
				"is_right_infinite": -1
			}`,

			expIntvl: Float64Interval{
				Start:       math.Inf(-1),
				End:         math.Inf(-1),
				IsLeftOpen:  true,
				IsRightOpen: true,
			},
		},
		{
			name: "parse error",

			in: "not a json [-177.03 568000]",

			expErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			fi := Float64Interval{}

			err := json.Unmarshal([]byte(tc.in), &fi)

			if tc.expErr {
				r.Error(err)
			} else {
				r.NoError(err)
				r.Equal(tc.expIntvl, fi)

				bs, err := json.Marshal(fi)
				r.NoError(err)

				r.JSONEq(tc.in, string(bs))
			}
		})
	}
}
