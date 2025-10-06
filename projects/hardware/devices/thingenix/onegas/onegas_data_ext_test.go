package onegas

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"
)

func TestDataExUnmarshalMarshal(t *testing.T) {
	cases := []struct {
		name string

		in     []byte
		expRes DataExt
		expErr error
	}{
		{
			name: "valid input",

			in: []byte{
				0x0a,                   // gas type
				0x48, 0x71, 0x00, 0x00, // gas value
				0xe6, 0x09, // temperature
				0x55, 0x44, 0x00, 0x00, // gas value mg/m3
			},
			expRes: DataExt{
				TemperatureRaw:  2534,
				GasType:         gt.GasTypeCO2,
				GasValueRaw:     0x7148,
				GasValueMgM3Raw: 0x4455,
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

func TestDataExNormalization(t *testing.T) {
	d := DataExt{
		TemperatureRaw:  2534,
		GasValueRaw:     40000,
		GasValueMgM3Raw: 50000,
	}

	r := require.New(t)

	r.Equal(25.34, d.GetTemperatureNormalized())
	r.Equal(400.0, d.GetGasValueNormalized())
	r.Equal(500.0, d.GetGasValueNormalizedMgM3())
}
