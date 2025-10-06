package hub

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInternalSensorsDataUnmarshalMarshal(t *testing.T) {
	cases := []struct {
		name string

		in     []byte
		expRes InternalSensorsData
		expErr error
	}{
		{
			name: "a-ok",

			in: []byte{
				0x02, 0x01, // voltage, LE
				0x03,       // battery charge level
				0b101,      // bit flags
				0xf3, 0xff, // temperature, LE (int16, =-13)
				0xf1, // g-sensor X (int8, =-15)
				0xf2, // g-sensor Y (int8, =-14)
				0xf3, // g-sensor Z (int8, =-13)
			},
			expRes: InternalSensorsData{
				BatteryVoltageRaw:     0x0102,
				BatteryChargeLevelRaw: 0x03,
				Flags:                 0b101,
				TemperatureRaw:        -13,
				GXRaw:                 -15,
				GYRaw:                 -14,
				GZRaw:                 -13,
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

			res := InternalSensorsData{}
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

func TestInternalSensorsDataNormalizations(t *testing.T) {
	isd := InternalSensorsData{
		BatteryVoltageRaw:     12345,
		BatteryChargeLevelRaw: 78,
		GXRaw:                 -1,
		GYRaw:                 -2,
		GZRaw:                 -3,
	}

	r := require.New(t)

	r.Equal(12.345, isd.GetBatteryVoltageNormalized())
	r.Equal(78.0, isd.GetBatteryChargeLevelNormalized())
	r.Equal(-0.01, isd.GetGXNormalized())
	r.Equal(-0.02, isd.GetGYNormalized())
	r.Equal(-0.03, isd.GetGZNormalized())
}
