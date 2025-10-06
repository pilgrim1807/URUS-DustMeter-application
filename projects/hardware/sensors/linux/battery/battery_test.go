package battery

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestOutputSchema(t *testing.T) {
	r := require.New(t)
	source := New("testdata/axp20x-battery")
	r.Equal([]schema.Channel{
		"capacity",
		"current",
		"health",
		"status",
		"voltage",
	}, source.OutputChannels())
}

func TestBatterySource(t *testing.T) {
	cases := []struct {
		name   string
		source string
		expRes data.Values
		expErr error
	}{
		{
			name:   "a-ok",
			source: "testdata/axp20x-battery",
			expRes: data.Values{
				"capacity": 69,
				"current":  0.305,
				"voltage":  3.967,
				"health":   HealthGood,
				"status":   StatusCharging,
			},
		},
		{
			name:   "unknown health and status value",
			source: "testdata/unknown_health_and_status",
			expRes: data.Values{
				"capacity": 69,
				"current":  0.305,
				"voltage":  3.967,
				"health":   HealthInvalid,
				"status":   StatusInvalid,
			},
		},
		{
			name:   "parse number error",
			source: "testdata/parse_error",
			expErr: errors.New("invalid float value `not a number`"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			source := New(tc.source)
			readings, err := source.Poll(context.Background())
			if tc.expErr == nil {
				r.NoError(err)
				r.Equal(tc.expRes, readings)
			} else {
				r.ErrorContains(err, tc.expErr.Error())
			}
		})
	}
}
