package sensors

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDataExtUnmarshalMarshal(t *testing.T) {
	cases := []struct {
		name string

		in     []byte
		expRes SensorInfo
		expErr error
	}{
		{
			name: "a-ok",

			in: []byte{
				0x02, 0x00, // sensor type, LE
				0xff,                   // sensor capabilities flags, LE
				0x55,                   // run period, LE
				0x01, 0x02, 0x03, 0x04, // sensor serial number 8 bytes
				0x05, 0x06, 0x07, 0x08,
			},
			expRes: SensorInfo{
				SensorType:         2,
				SensorCapabilities: 0xff,
				SensorRunPeriod:    0x55,
				SensorSerialNumber: [8]uint8{1, 2, 3, 4, 5, 6, 7, 8},
			},
		},
		{
			name: "short input",

			in:     []byte{0x02, 0x00},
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

			res := SensorInfo{}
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
