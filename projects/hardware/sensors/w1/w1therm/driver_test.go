package w1therm

import (
	"context"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestPoll(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		expOut data.Values
		expErr error
	}{
		{
			name: "a-ok",
			path: "testdata/valid",
			expOut: data.Values{
				"value": 24.125,
			},
		},
		{
			name:   "invalid data",
			path:   "testdata/invalid_data",
			expErr: errors.New("invalid data"),
		},
		{
			name:   "no crc",
			path:   "testdata/no_crc",
			expErr: errors.New("error parsing crc"),
		},
		{
			name:   "invalid crc",
			path:   "testdata/invalid_crc",
			expErr: errors.New("invalid crc"),
		},
		{
			name:   "no temp",
			path:   "testdata/no_temp",
			expErr: errors.New("error parsing temperature"),
		},
		{
			name:   "invalid temp value",
			path:   "testdata/invalid_temp",
			expErr: errors.New("failed to convert temperature value"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			ctx := context.Background()

			drv, err := New(tc.path)
			r.NoError(err)

			readings, err := drv.Poll(ctx)
			if tc.expErr == nil {
				r.NoError(err)
				r.Equal(tc.expOut, readings)
			} else {
				r.ErrorContains(err, tc.expErr.Error())
			}
		})
	}
}

func TestOutputChannels(t *testing.T) {
	r := require.New(t)

	drv, err := New("testdata/valid")
	r.NoError(err)
	r.Equal([]schema.Channel{
		"value",
	}, drv.OutputChannels())
}
