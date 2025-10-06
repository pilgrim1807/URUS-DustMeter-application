package airxd

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/devices/thingenix/adapters/trolex/airxd"
	"urus.city/projects/hardware/engine/data"
)

func TestDecoder(t *testing.T) {
	r := require.New(t)

	sensorData := airxd.Data{
		Counts:                        [24]uint16{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23},
		SamplingPeriodRaw:             12300,
		SampleFlowRateRaw:             32100,
		TemperatureRaw:                11100,
		HumidityRaw:                   4400,
		PMASizeRaw:                    100,
		PMBSizeRaw:                    200,
		PMCSizeRaw:                    300,
		PMDSizeRaw:                    400,
		TotalSuspendedParticulatesRaw: 22200,
		SupplyVoltageRaw:              35000,
		LaserCurrentRaw:               10,
		FanCurrentRaw:                 22,
		Status:                        77,
	}

	raw, err := sensorData.MarshalBinary()
	r.NoError(err)
	r.Equal(lenReadingsResponse, len(raw))

	decoder := NewDecoder()
	values, err := decoder.Decode(raw)
	r.NoError(err)

	r.Equal(data.Values{
		"bin0":               0,
		"bin1":               1,
		"bin2":               2,
		"bin3":               3,
		"bin4":               4,
		"bin5":               5,
		"bin6":               6,
		"bin7":               7,
		"bin8":               8,
		"bin9":               9,
		"bin10":              10,
		"bin11":              11,
		"bin12":              12,
		"bin13":              13,
		"bin14":              14,
		"bin15":              15,
		"bin16":              16,
		"bin17":              17,
		"bin18":              18,
		"bin19":              19,
		"bin20":              20,
		"bin21":              21,
		"bin22":              22,
		"bin23":              23,
		"samplingPeriod_s":   123,
		"sampleFlowRate_mls": 321,
		"temperature":        111,
		"humidity":           44,
		"pm1":                1,
		"pm25":               2,
		"pm425":              3,
		"pm10":               4,
		"tsp":                222,
		"supplyVoltage":      35,
		"laserCurrent_mA":    10,
		"fanCurrent_mA":      22,
		"status":             77,
	}, values)
}
