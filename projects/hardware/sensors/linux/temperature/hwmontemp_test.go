package hwmontemp

import (
	"context"
	"testing"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/engine/data"
)

func TestParseData(t *testing.T) {
	r := require.New(t)

	type testCase struct {
		name     string
		in       []byte
		expOut   float64
		expError error
	}

	tcs := []testCase{
		{
			name:   "valid value",
			in:     []byte("50147\n"),
			expOut: 50.147,
		},
		{
			name:     "invalid value",
			in:       []byte("blah"),
			expError: errors.New("strconv.ParseFloat: parsing \"blah\": invalid syntax"),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			f, err := parseData(tc.in)
			if tc.expError == nil {
				r.NoError(err)
				r.Equal(tc.expOut, f)
			} else {
				r.Error(err)
				r.Equal(tc.expError.Error(), err.Error())
			}
		})
	}
}

func TestHWMonTemperatureSensor(t *testing.T) {
	r := require.New(t)

	sensor := New("testdata/hwmon0/temp1_input")
	rds, err := sensor.Poll(context.Background())
	r.NoError(err)
	r.Equal(data.Values{
		"value": 33,
	}, rds)
	r.Equal(sensor.OutputChannels(), lo.Keys(rds))
}
