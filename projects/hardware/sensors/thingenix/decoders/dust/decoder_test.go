package dust

import (
	"testing"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/devices/thingenix/dust"
	"urus.city/projects/hardware/engine/data"
)

func TestDecoder(t *testing.T) {
	r := require.New(t)

	sensorData := dust.Data{
		StatusCode: 1,
		Bins: [24]uint16{
			0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23,
		},
		Bin1MToF:              32,
		Bin3MToF:              49,
		Bin5MToF:              40,
		Bin7MToF:              48,
		SamplingPeriod:        1000,
		SampleFlowRate:        306,
		Temperature:           269,
		Humidity:              348,
		PM1:                   0.7401021,
		PM25:                  3.3459132,
		PM10:                  12.9336605,
		RejectCountGlitch:     5,
		RejectCountTOF:        10,
		RejectCountRatio:      209,
		RejectCountOutOfRange: 17,
		FanRevCount:           32,
		LaserStatus:           0x269,
	}

	raw, err := sensorData.MarshalBinary()
	r.NoError(err)
	r.Equal(lenReadingsResponse, len(raw))

	decoder := NewDecoder()
	values, err := decoder.Decode(raw)
	r.NoError(err)

	r.Equal(data.Values{
		"status":                    1,
		"bin0":                      0,
		"bin1":                      1,
		"bin2":                      2,
		"bin3":                      3,
		"bin4":                      4,
		"bin5":                      5,
		"bin6":                      6,
		"bin7":                      7,
		"bin8":                      8,
		"bin9":                      9,
		"bin10":                     10,
		"bin11":                     11,
		"bin12":                     12,
		"bin13":                     13,
		"bin14":                     14,
		"bin15":                     15,
		"bin16":                     16,
		"bin17":                     17,
		"bin18":                     18,
		"bin19":                     19,
		"bin20":                     20,
		"bin21":                     21,
		"bin22":                     22,
		"bin23":                     23,
		"bin1mtof":                  32,
		"bin3mtof":                  49,
		"bin5mtof":                  40,
		"bin7mtof":                  48,
		"sampling_period":           1000,
		"sample_flow_rate":          306,
		"temperature":               26.9,
		"humidity":                  34.8,
		"pm1":                       0.7401021122932434,
		"pm2.5":                     3.3459131717681885,
		"pm10":                      12.933660507202148,
		"reject_count_glitch":       5,
		"reject_count_tof":          10,
		"reject_count_ratio":        209,
		"reject_count_out_of_range": 17,
		"fan_rev_count":             32,
		"laser_status":              0x269,
	}, values)
}
