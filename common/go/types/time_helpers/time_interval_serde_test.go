package time_helpers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestScannerValuerInterfaces(t *testing.T) {
	r := require.New(t)

	type sample struct {
		str             string
		expRepr         string
		expTimeInterval TimeInterval
	}

	var (
		validSamples = []sample{
			{
				str:     `["2018-10-26 15:55:28.356899","2018-10-26 15:56:28.356861")`,
				expRepr: `["2018-10-26 15:55:28.356899Z","2018-10-26 15:56:28.356861Z")`,
				expTimeInterval: TimeInterval{
					Start:       time.Date(2018, time.October, 26, 15, 55, 28, 356899000, time.UTC),
					End:         time.Date(2018, time.October, 26, 15, 56, 28, 356861000, time.UTC),
					IsRightOpen: true,
				},
			},
			{
				str:     `["2010-01-01 14:30:00+03:00","2010-01-01 15:30:00"]`,
				expRepr: `["2010-01-01 14:30:00+03:00","2010-01-01 15:30:00Z"]`,
				expTimeInterval: TimeInterval{
					Start: time.Date(2010, time.January, 1, 14, 30, 00, 0, time.FixedZone("", 3*60*60)),
					End:   time.Date(2010, time.January, 1, 15, 30, 00, 0, time.UTC),
				},
			},
			{
				str:     `("2018-08-12 15:04:05+00","2018-08-14 15:08:05+00"]`,
				expRepr: `("2018-08-12 15:04:05Z","2018-08-14 15:08:05Z"]`,
				expTimeInterval: TimeInterval{
					Start:      time.Date(2018, time.August, 12, 15, 4, 5, 0, time.UTC),
					End:        time.Date(2018, time.August, 14, 15, 8, 5, 0, time.UTC),
					IsLeftOpen: true,
				},
			},
		}
		invalidSamples = []string{
			"not-a-time-range at all",
			`["2018-10-26 15:55:28.356899"]`,
		}
	)

	for _, t := range validSamples {
		ti := TimeInterval{}

		err := ti.Scan([]byte(t.str))
		r.NoError(err)

		r.Equal(t.expTimeInterval, ti)

		v, err := ti.Value()
		r.NoError(err)
		r.Equal(t.expRepr, v.(string))
	}

	for _, t := range invalidSamples {
		ti := TimeInterval{}

		err := ti.Scan([]byte(t))
		r.Error(err)
	}
}
