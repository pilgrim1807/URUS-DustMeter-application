package hub

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSensorDataEnvelopeBulkUnmarshal(t *testing.T) {
	cases := []struct {
		name string

		in     []byte
		expRes SensorDataEnvelopeBulk
		expErr error
	}{
		{
			name: "a-ok (1 msg)",

			in: []byte{
				0x01,       // port
				0x03, 0x02, // sensor type, LE
				0x04,                   // payload size
				0x05, 0x06, 0x07, 0x08, // payload
			},
			expRes: SensorDataEnvelopeBulk{
				SensorDataEnvelope{
					Port:        1,
					SensorType:  0x0203,
					PayloadSize: 0x04,
					Payload:     []byte{0x05, 0x06, 0x07, 0x08},
				},
			},
		},
		{
			name: "a-ok (2 msgs)",

			in: []byte{
				// msg 1
				0x01,       // port
				0x03, 0x02, // sensor type, LE
				0x04,                   // payload size
				0x05, 0x06, 0x07, 0x08, // payload

				// msg 2
				0x02,       // port
				0x02, 0x03, // sensor type, LE
				0x03,             // payload size
				0x05, 0x06, 0x07, // payload
			},
			expRes: SensorDataEnvelopeBulk{
				SensorDataEnvelope{
					Port:        1,
					SensorType:  0x0203,
					PayloadSize: 0x04,
					Payload:     []byte{0x05, 0x06, 0x07, 0x08},
				},
				SensorDataEnvelope{
					Port:        2,
					SensorType:  0x0302,
					PayloadSize: 0x03,
					Payload:     []byte{0x05, 0x06, 0x07},
				},
			},
		},
		{
			name: "a-ok (0 msgs)",

			in:     []byte{},
			expRes: SensorDataEnvelopeBulk{},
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

			in:     []byte{0x12},
			expErr: io.ErrUnexpectedEOF,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := SensorDataEnvelopeBulk{}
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
