package mosreg

import (
	"io/ioutil"
	"testing"
	"time"

	"urus.city/projects/hardware/sensors"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/locators"
)

func TestV2(t *testing.T) {
	r := require.New(t)

	sample, err := ioutil.ReadFile("testdata/v2-sample.json")
	r.NoError(err)

	data, err := newV2(
		"test-device",
		time.Date(2022, 01, 02, 03, 04, 05, 0, time.UTC),
		&locators.LocationInfo{
			Latitude:  12.34,
			Longitude: 34.12,
		},
		[]sensors.Reading{
			{
				Name:  "test-value",
				Value: 98.76,
			},
		},
	)
	r.NoError(err)
	r.JSONEq(string(sample), string(data))
}
