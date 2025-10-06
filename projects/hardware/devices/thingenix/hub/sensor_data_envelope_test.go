package hub

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSensorDataEnvelopeUnmarshalMarshal(t *testing.T) {
	cases := []struct {
		name string

		in     []byte
		expRes SensorDataEnvelope
		expErr error
	}{
		{
			name: "a-ok",

			in: []byte{
				0x01,       // port
				0x03, 0x02, // sensor type, LE
				0x04,                   // payload size
				0x05, 0x06, 0x07, 0x08, // payload
			},
			expRes: SensorDataEnvelope{
				Port:        1,
				SensorType:  0x0203,
				PayloadSize: 0x04,
				Payload:     []byte{0x05, 0x06, 0x07, 0x08},
			},
		},
		{
			name: "short payload",

			in: []byte{
				0x01,       // port
				0x03, 0x02, // sensor type, LE
				0x04,             // payload size
				0x05, 0x06, 0x07, // short payload
			},
			expErr: io.ErrUnexpectedEOF,
		},
		{
			name: "short input",

			in:     []byte{0x12, 0x2},
			expErr: io.ErrUnexpectedEOF,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := SensorDataEnvelope{}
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
