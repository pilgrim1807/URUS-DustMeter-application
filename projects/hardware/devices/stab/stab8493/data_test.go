package stab8493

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
				0x66, 0x66, // Voltage hi
				0x41, 0x3a, // Voltage lo
				0x00, 0x00, // skip bytes
				0x00, 0x00, // ...
				0x5c, 0x29, // COD hi
				0x3f, 0x9f, // COD lo
				0x6c, 0x57, // TUR hi
				0x42, 0x27, // TUR lo
				0xd2, 0x89, // Nitrate hi
				0x3c, 0x5e, // Nitrate lo
				0xec, 0xc0, // TOC hi
				0x3e, 0xfe, // TOC lo
			},
			expOut: Data{
				ChemicalOxygenDemand: 1.245,
				Turbidity:            41.8558,
				Nitrate:              0.0136,
				TotalOrganicCarbon:   0.4979,
				Voltage:              11.65,
			},
		},
		{
			name:   "truncated data voltage",
			in:     []byte{0x66, 0x66},
			expErr: errors.New("read voltage value"),
		},
		{
			name:   "truncated data skip bytes",
			in:     []byte{0x66, 0x66, 0x41, 0x3a, 0x00, 0x00, 0x00},
			expErr: errors.New("skip bytes"),
		},
		{
			name:   "truncated data COD",
			in:     []byte{0x66, 0x66, 0x41, 0x3a, 0x00, 0x00, 0x00, 0x00},
			expErr: errors.New("read COD value"),
		},
		{
			name:   "truncated data TUR",
			in:     []byte{0x66, 0x66, 0x41, 0x3a, 0x00, 0x00, 0x00, 0x00, 0x5c, 0x29, 0x3f, 0x9f},
			expErr: errors.New("read turbidity value"),
		},
		{
			name:   "truncated data nitrate",
			in:     []byte{0x66, 0x66, 0x41, 0x3a, 0x00, 0x00, 0x00, 0x00, 0x5c, 0x29, 0x3f, 0x9f, 0x6c, 0x57, 0x42, 0x27},
			expErr: errors.New("read nitrate value"),
		},
		{
			name:   "truncated data TOC",
			in:     []byte{0x66, 0x66, 0x41, 0x3a, 0x00, 0x00, 0x00, 0x00, 0x5c, 0x29, 0x3f, 0x9f, 0x6c, 0x57, 0x42, 0x27, 0xd2, 0x89, 0x3c, 0x5e},
			expErr: errors.New("read TOC value"),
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
