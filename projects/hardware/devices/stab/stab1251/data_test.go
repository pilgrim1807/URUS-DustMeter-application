package stab1251

import (
	"errors"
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
			name: "maybe valid data",
			in: []byte{
				0x96, 0x53, // pH hi
				0x41, 0x00, // pH lo
				0x00, 0x00, // temperature hi
				0x41, 0xc0, // temperature lo
			},
			expOut: Data{
				PH:          8.0367,
				Temperature: 24,
			},
		},
		{
			name:   "truncated data pH",
			in:     []byte{0x40, 0xa0, 0x00},
			expErr: errors.New("read pH"),
		},
		{
			name:   "truncated data temp",
			in:     []byte{0x40, 0xa0, 0x00, 0x00, 0x41, 0xc0},
			expErr: errors.New("read temperature"),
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
