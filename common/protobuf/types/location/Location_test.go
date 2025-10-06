package location

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	type testCase struct {
		name     string
		inLat    float64
		inLong   float64
		expOut   string
		expError error
	}

	tcs := []testCase{
		{
			name:   "Moscow (positive)",
			inLat:  55.751244,
			inLong: 37.618423,
			expOut: "55.751244,37.618423",
		},
		{
			name:   "London (positive)",
			inLat:  51.509865,
			inLong: -0.118092,
			expOut: "51.509865,-0.118092",
		},
		{
			name:   "Brazil (positive)",
			inLat:  -15.793889,
			inLong: -47.882778,
			expOut: "-15.793889,-47.882778",
		},
		{
			name:   "Zero precision (positive)",
			inLat:  55.0,
			inLong: 37.0,
			expOut: "55,37",
		},
		{
			name:     "4th dimension (negative case, wrong latitude)",
			inLat:    -91,
			inLong:   -180,
			expError: errors.New("latitude is out of range"),
		},
		{
			name:     "4th dimension (negative case, wrong longitude)",
			inLat:    -90,
			inLong:   -181,
			expError: errors.New("longitude is out of range"),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			c, err := New(tc.inLat, tc.inLong)
			if tc.expError != nil {
				r.Error(err)
				r.Equal(tc.expError.Error(), err.Error())
			} else {
				r.NoError(err)
				r.Equal(tc.expOut, c.String())
			}
		})
	}
}

func TestNewFromString(t *testing.T) {
	type testCase struct {
		name     string
		in       string
		expOut   string
		expError error
	}

	tcs := []testCase{
		{
			name:   "Moscow (valid)",
			in:     "55.751244,37.618423",
			expOut: "55.751244,37.618423",
		},
		{
			name:   "London (valid)",
			in:     "51.509865,-0.118092",
			expOut: "51.509865,-0.118092",
		},
		{
			name:   "Brazil (valid)",
			in:     "-15.793889,-47.882778",
			expOut: "-15.793889,-47.882778",
		},
		{
			name:     "invalid latitude (<-90)",
			in:       "-91,-180",
			expError: errors.New("latitude is out of range"),
		},
		{
			name:     "invalid latitude (>90)",
			in:       "91,180",
			expError: errors.New("latitude is out of range"),
		},
		{
			name:     "invalid longitude (<-180)",
			in:       "-90,-181",
			expError: errors.New("longitude is out of range"),
		},
		{
			name:     "invalid longitude (>180)",
			in:       "90,181",
			expError: errors.New("longitude is out of range"),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			c, err := FromString(tc.in)
			if tc.expError != nil {
				r.Error(err)
				r.Equal(tc.expError.Error(), err.Error())
			} else {
				r.NoError(err)
				r.Equal(tc.expOut, c.String())
			}
		})
	}
}

func TestLocationString(t *testing.T) {
	r := require.New(t)

	m := &Location{
		lat:  55.751244,
		long: 37.618423,
	}

	r.Equal("55.751244,37.618423", m.String())
}

func TestLocationProto(t *testing.T) {
	r := require.New(t)

	l, err := FromString("55.751244,37.618423")
	r.NoError(err)

	pbl, err := l.Proto()
	r.NoError(err)

	rl, err := FromProto(pbl)
	r.NoError(err)

	r.Equal("55.751244,37.618423", rl.String())
}
