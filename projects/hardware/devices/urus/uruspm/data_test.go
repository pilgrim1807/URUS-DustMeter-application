package uruspm

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMarshalUnmarshal(t *testing.T) {
	rawInput := []byte{
		0x0, 0x1, // Bin0
		0x0, 0x2, // Bin1
		0x0, 0x3, // Bin2
		0x0, 0x4, // Bin3
		0x0, 0x5, // Bin4
		0x0, 0x6, // Bin5
		0x0, 0x7, // Bin6
		0x0, 0x8, // Bin7
		0x0, 0x9, // Bin8
		0x0, 0xa, // Bin9
		0x0, 0xb, // Bin10
		0x0, 0xc, // Bin11
		0x0, 0xd, // Bin12
		0x0, 0xe, // Bin13
		0x0, 0xf, // Bin14
		0x0, 0x10, // Bin15
		0x0, 0x11, // Bin16
		0x0, 0x12, // Bin17
		0x0, 0x13, // Bin18
		0x0, 0x14, // Bin19
		0x0, 0x15, // Bin20
		0x0, 0x16, // Bin21
		0x0, 0x17, // Bin22
		0x0, 0x18, // Bin23
		0x0, 0x1a, // Bin1Mtof  (значение 0x1a = 26)
		0x0, 0x18, // Bin3Mtof  (0x18 = 24)
		0x0, 0x28, // Bin5Mtof  (0x28 = 40)
		0x0, 0x2e, // Bin7Mtof  (0x2e = 46)
		0x1, 0x3, // SamplingPeriod (259)
		0x1, 0xdc, // SampleFlowRate (476)
		0x6b, 0x15, // Temperature (27413)
		0x2c, 0x14, // Humidity (11284)
		0xaa, 0xb9, 0x40, 0x74, // PMA (float32)
		0xd0, 0x93, 0x41, 0x1f, // PMB (float32)
		0x60, 0xf2, 0x42, 0x6, // PMC (float32)
		0x0, 0x38, // RejectCountGlitch (56)
		0x0, 0x22, // RejectCountLongTof (34)
		0x1, 0x71, // RejectCountRatio (369)
		0x0, 0x11, // RejectCountOutOfRange (17)
		0x0, 0xc0, // FanRevCount (192)
		0x2, 0x50, // LaserStatus (592)
		0x49, 0x20, 0x0a, 0x94, // SerialNumber (0x49200a94)
		0x0, 0x4, // FirmwareVersion (4)
		0x3F, 0x80, 0x00, 0x00, // RawPM10 (float32 = 1.0)
		0x40, 0x00, 0x00, 0x00, // RawPM25 (float32 = 2.0)
	}

	t.Run("valid input", func(t *testing.T) {
		var data Data

		r := require.New(t)
		err := data.UnmarshalBinary(rawInput)
		r.NoError(err)

		expOut := Data{
			Bins: [24]uint16{
				1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12,
				13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24,
			},
			Bin1Mtof:              26,
			Bin3Mtof:              24,
			Bin5Mtof:              40,
			Bin7Mtof:              46,
			SamplingPeriod:        259,
			SampleFlowRate:        476,
			Temperature:           27413,
			Humidity:              11284,
			PMA:                   3.82292,
			PMB:                   9.988421,
			PMC:                   33.594673,
			RejectCountGlitch:     56,
			RejectCountLongTof:    34,
			RejectCountRatio:      369,
			RejectCountOutOfRange: 17,
			FanRevCount:           192,
			LaserStatus:           592,
			SerialNumber:          0x49200a94,
			FirmwareVersion:       4,
			RawPM10:               1.0,
			RawPM25:               2.0,
		}

		r.Equal(expOut, data)
		r.Equal(28.201724269474326, data.GetNormalizedTemperature())

		r.Equal(3822.920083999634, data.GetNormalizedPMA())
		r.Equal(9988.421440124512, data.GetNormalizedPMB())
		r.Equal(33594.67315673828, data.GetNormalizedPMC())
		r.Equal(1000.0, data.GetNormalizedRaw10PM())
		r.Equal(2000.0, data.GetNormalizedRaw25PM())
		r.Equal(17.21828030823224, data.GetNormalizedHumidity())

		res, err := data.MarshalBinary()
		r.NoError(err)
		r.Equal(rawInput, res)
	})

	t.Run("truncated input", func(t *testing.T) {
		cases := []struct {
			field     string
			inputSize int
		}{
			{"Bins", 10},
			{"Bin1Mtof", 49},
			{"Bin3Mtof", 51},
			{"Bin5Mtof", 53},
			{"Bin7Mtof", 55},
			{"SamplingPeriod", 57},
			{"SampleFlowRate", 59},
			{"Temperature", 61},
			{"Humidity", 63},
			{"PMA", 67},
			{"PMB", 71},
			{"PMC", 75},
			{"RejectCountGlitch", 77},
			{"RejectCountLongTof", 79},
			{"RejectCountRatio", 81},
			{"RejectCountOutOfRange", 83},
			{"FanRevCount", 85},
			{"LaserStatus", 87},
			{"SerialNumber", 91},
			{"FirmwareVersion", 93},
			{"RawPM10", 97},
			{"RawPM25", 101},
		}

		for _, tc := range cases {
			t.Run(tc.field, func(t *testing.T) {
				var data Data
				r := require.New(t)
				input := rawInput[:tc.inputSize]
				err := data.UnmarshalBinary(input)
				r.ErrorContains(err, fmt.Sprintf("failed to read %s", tc.field))
			})
		}
	})
}
