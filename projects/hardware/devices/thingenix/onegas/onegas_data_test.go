package onegas

import (
	"io"
	"log"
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
			name: "valid input",

			in: []byte{
				0x0a,                   // gas type
				0x48, 0x71, 0x00, 0x00, // gas value
				0xe6, 0x09, // temperature
			},
			expRes: Data{
				TemperatureRaw: 2534,
				GasType:        gt.GasTypeCO2,
				GasValueRaw:    0x7148,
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

			log.Println(res.GasValueRaw, res.GetGasValueNormalized())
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
		TemperatureRaw: 2534,
		GasValueRaw:    40000,
	}

	r := require.New(t)

	r.Equal(25.34, d.GetTemperatureNormalized())
	r.Equal(400.0, d.GetGasValueNormalized())
}
