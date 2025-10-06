package mosreg

import (
	"io/ioutil"
	"testing"
	"time"

	"urus.city/projects/hardware/sensors"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/locators"
)

func TestThingenix(t *testing.T) {
	r := require.New(t)

	sample, err := ioutil.ReadFile("testdata/sample.json")
	r.NoError(err)

	data, err := newThingenix(
		"59e5149af0e94921cd108e8b",
		time.Date(2018, 01, 12, 14, 42, 29, 926000000, time.UTC),
		&locators.LocationInfo{
			Latitude:  123,
			Longitude: 35.4345,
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
