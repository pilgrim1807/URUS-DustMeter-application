package stab4151

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMarshalUnmarshal(t *testing.T) {
	type testCase struct {
		name   string
		in     []byte
		expOut Data
		expErr error
	}

	tcs := []testCase{
		{
			// TODO: replace fake data with data taken from the real device
			name: "maybe valid data",
			in: []byte{
				0x00, 0x00, // oxygen lo
				0x41, 0x20, // oxygen hi
				0x00, 0x00, // skip bytes
				0x00, 0x00, // ...
				0x00, 0x00, // temperature hi
				0x41, 0xc0, // temperature lo
			},
			expOut: Data{
				Oxygen:      10,
				Temperature: 24,
			},
		},
		{
			name:   "truncated data",
			in:     []byte{0x41, 0x20},
			expErr: io.ErrUnexpectedEOF,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			var data Data

			r := require.New(t)

			err := data.UnmarshalBinary(tc.in)
			if tc.expErr != nil {
				r.ErrorContains(err, tc.expErr.Error())
				return
			}
			r.NoError(err)
			r.Equal(tc.expOut, data)

			res, err := data.MarshalBinary()
			r.NoError(err)
			r.Equal(tc.in, res)
		})
	}
}
