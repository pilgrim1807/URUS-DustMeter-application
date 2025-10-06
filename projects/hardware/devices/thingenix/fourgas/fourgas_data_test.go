package fourgas

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"
)

func TestDataUnmarshalMarshal(t *testing.T) {
	cases := []struct {
		name string

		in     []byte
		expRes Data
		expErr error
	}{
		{
			name: "a-ok",

			in: []byte{
				0xa4, 0x9, // temperature, LE (int16, =-13)
				0x64, 0x10, // humidity, LE
				0x6, 0x48, 0x96, 0x0, // pressure, LE
				// gas 1
				0x3,                // gas type =SO2
				0x1, 0x0, 0x0, 0x0, // value ppm, LE
				// gas 2
				0x0,                // gas type no sensor
				0x0, 0x0, 0x0, 0x0, // value ppm, LE
				// gas 3
				0x0,                // gas type no sensor
				0x0, 0x0, 0x0, 0x0, // value ppm, LE
				// gas 4
				0x6,                // gas type =H2S
				0x0, 0x0, 0x0, 0x0, // value ppm, LE
				0xff, // extra byte
			},
			expRes: Data{
				TemperatureRaw: 2468,
				HumidityRaw:    0x1064,
				AtmPressureRaw: 0x964806,
				GasReadings: [4]GasReadingV1{
					{
						GasType:  gt.GasTypeSO2,
						ValueRaw: 1,
					},
					{
						GasType:  gt.GasTypeNoSensor,
						ValueRaw: 0,
					},
					{
						GasType:  gt.GasTypeNoSensor,
						ValueRaw: 0,
					},
					{
						GasType:  gt.GasTypeH2S,
						ValueRaw: 0,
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

			res := Data{}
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

func TestDataNormalization(t *testing.T) {
	d := Data{
		TemperatureRaw: 1234,
		HumidityRaw:    3215,
		AtmPressureRaw: 4440,
		GasReadings: [4]GasReadingV1{
			{ValueRaw: 775},
		},
		SensorStatus: 0,
	}

	r := require.New(t)

	r.Equal(12.34, d.GetTemperatureNormalized())
	r.Equal(32.15, d.GetHumidityNormalized())
	r.Equal(44.40, d.GetAtmPressureNormalized())
	r.Equal(7.75, d.GasReadings[0].GetValueNormalized())
}
