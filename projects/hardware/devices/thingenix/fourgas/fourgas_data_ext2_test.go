package fourgas

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"
)

func TestDataExt2UnmarshalMarshal(t *testing.T) {
	cases := []struct {
		name string

		in     []byte
		expRes DataExt2
		expErr error
	}{
		{
			name: "a-ok",

			in: []byte{
				0x6d, 0x8, // temperature
				0xbf, 0xd, // humidity
				0x57, 0x27, 0x98, 0x0, // pressure
				0xff, // status
				// gas 1
				0x1,
				0xcd, 0xcc, 0xcc, 0x3d, // value ppm
				0xae, 0x47, 0xe1, 0x3d, // current
				0x8f, 0xc2, 0xf5, 0x3d, // value mg/m3
				// gas 2
				0x2,
				0xcd, 0xcc, 0x4c, 0x3e,
				0x3d, 0xa, 0x57, 0x3e,
				0xae, 0x47, 0x61, 0x3e,
				// gas 3
				0x3,
				0x9a, 0x99, 0x99, 0x3e,
				0x52, 0xb8, 0x9e, 0x3e,
				0xa, 0xd7, 0xa3, 0x3e,
				// gas 4
				0x4,
				0xcd, 0xcc, 0xcc, 0x3e,
				0x85, 0xeb, 0xd1, 0x3e,
				0x3d, 0xa, 0xd7, 0x3e,
			},
			expRes: DataExt2{
				TemperatureRaw: 2157,
				HumidityRaw:    3519,
				AtmPressureRaw: 9971543,
				GasReadings: [4]GasReadingV2{
					{
						GasType:      gt.GasTypeCO,
						ValueRaw:     0.10,
						CurrentRaw:   0.11,
						ValueMgM3Raw: 0.12,
					},
					{
						GasType:      gt.GasTypeNO2,
						ValueRaw:     0.20,
						CurrentRaw:   0.21,
						ValueMgM3Raw: 0.22,
					},
					{
						GasType:      gt.GasTypeSO2,
						ValueRaw:     0.30,
						CurrentRaw:   0.31,
						ValueMgM3Raw: 0.32,
					},
					{
						GasType:      gt.GasTypeO3,
						ValueRaw:     0.40,
						CurrentRaw:   0.41,
						ValueMgM3Raw: 0.42,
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

			res := DataExt2{}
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
