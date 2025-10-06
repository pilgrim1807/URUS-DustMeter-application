package fourgas

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"
)

func TestDataExtUnmarshalMarshal(t *testing.T) {
	cases := []struct {
		name string

		in     []byte
		expRes DataExt
		expErr error
	}{
		{
			name: "a-ok",

			in: []byte{
				0xf3, 0xff, // temperature, LE (int16, =-13)
				0x02, 0x01, // humidity, LE
				0x06, 0x05, 0x04, 0x03, // pressure, LE
				// gas 1
				0x01,                // gas type =CO
				0x28, 0x0, 0x0, 0x0, // value, LE
				0x27, 0x7b, 0x0, 0x0, // current, LE
				0x31, 0x0, 0x0, 0x0, // value mg/m3, LE
				// gas 2
				0x03,                // gas type =SO2
				0x01, 0x0, 0x0, 0x0, // value, LE
				0xd1, 0xf6, 0xff, 0xff, // current, LE
				0x3, 0x0, 0x0, 0x0, // value mg/m3, LE
				// gas 3
				0x06,                   // gas type =HS2
				0x02, 0x00, 0x00, 0x00, // value, LE
				0x1e, 0xed, 0xff, 0xff, // current, LE
				0x5, 0x0, 0x0, 0x0, // value mg/m3, LE
				// gas 4
				0x02,               // gas type =NO2
				0x2, 0x0, 0x0, 0x0, // value, LE
				0x7a, 0xd, 0x0, 0x0, // current, LE
				0x6, 0x0, 0x0, 0x0, // value mg/m3, LE

				0xFF, // extra byte
			},
			expRes: DataExt{
				TemperatureRaw: -13,
				HumidityRaw:    0x0102,
				AtmPressureRaw: 0x03040506,
				GasReadings: [4]GasReadingV1{
					{
						GasType:      gt.GasTypeCO,
						ValueRaw:     0x28,
						CurrentRaw:   0x7b27,
						ValueMgM3Raw: 0x31,
					},
					{
						GasType:      gt.GasTypeSO2,
						ValueRaw:     0x01,
						CurrentRaw:   -0x92f,
						ValueMgM3Raw: 0x3,
					},
					{
						GasType:      gt.GasTypeH2S,
						ValueRaw:     0x02,
						CurrentRaw:   -0x12e2,
						ValueMgM3Raw: 0x5,
					},
					{
						GasType:      gt.GasTypeNO2,
						ValueRaw:     0x2,
						CurrentRaw:   0x0d7a,
						ValueMgM3Raw: 0x6,
					},
				},
				SensorStatus: 0xFF,
			},
		},
		{
			name: "short input",

			in:     []byte{0x12, 0x02},
			expErr: io.ErrUnexpectedEOF,
		},
		{
			name: "empty input",

			in:     []byte{},
			expErr: io.ErrUnexpectedEOF,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := DataExt{}
			err := res.UnmarshalBinary(tc.in)

			if tc.expErr != nil {
				r.Error(err)
				r.ErrorIs(err, tc.expErr)
				return
			}

			r.NoError(err)
			r.Equal(tc.expRes, res)

			// marshal it back
			resB, err := res.MarshalBinary()
			r.NoError(err)
			r.Equal(tc.in, resB)
		})
	}
}

func TestDataExtNormalization(t *testing.T) {
	d := DataExt{
		TemperatureRaw: 1234,
		HumidityRaw:    3215,
		AtmPressureRaw: 4440,
		GasReadings: [4]GasReadingV1{
			{
				ValueRaw:     775,
				CurrentRaw:   1000,
				ValueMgM3Raw: 2000,
			},
		},
		SensorStatus: 0,
	}

	r := require.New(t)

	r.Equal(12.34, d.GetTemperatureNormalized())
	r.Equal(32.15, d.GetHumidityNormalized())
	r.Equal(44.40, d.GetAtmPressureNormalized())
	r.Equal(7.75, d.GasReadings[0].GetValueNormalized())
	r.Equal(10.0, d.GasReadings[0].GetCurrentNormalized())
	r.Equal(20.0, d.GasReadings[0].GetValueMgM3Normalized())
}
