package crc16ccitt

import (
	"fmt"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestTableData(t *testing.T) {
	// Just in case ...
	require.Len(t, table, 256)
}

func TestCalculateUint16(t *testing.T) {
	type testCase struct {
		in     []byte
		expOut uint16
	}

	tcs := []testCase{
		{
			in:     []byte{0xC6, 0xCE, 0xA2, 0x03},
			expOut: 0xE2B4,
		},
		{
			in:     []byte{0xC6, 0xCE, 0xA2, 0x03, 0xE2, 0xB4},
			expOut: 0,
		},
		{
			in:     []byte{},
			expOut: 0,
		},
	}

	for _, tc := range tcs {
		t.Run(fmt.Sprintf("in=%#v", tc.in), func(t *testing.T) {
			r := require.New(t)

			v, err := CalculateUint16(tc.in)
			r.NoError(err)
			r.Equal(tc.expOut, v)
		})
	}
}

func TestCalculateBytesLE(t *testing.T) {
	type testCase struct {
		in     []byte
		expOut []byte
	}

	tcs := []testCase{
		{
			in:     []byte{0xC6, 0xCE, 0xA2, 0x03},
			expOut: []byte{0xB4, 0xE2},
		},
		{
			in:     []byte{},
			expOut: []byte{0x00, 0x00},
		},
	}

	for _, tc := range tcs {
		t.Run(fmt.Sprintf("in=%#v", tc.in), func(t *testing.T) {
			r := require.New(t)

			v, err := CalculateBytesLE(tc.in)
			r.NoError(err)
			r.Equal(tc.expOut, v)
		})
	}
}

func TestCalculateBytesBE(t *testing.T) {
	type testCase struct {
		in     []byte
		expOut []byte
	}

	tcs := []testCase{
		{
			in:     []byte{0xC6, 0xCE, 0xA2, 0x03},
			expOut: []byte{0xE2, 0xB4},
		},
		{
			in:     []byte{},
			expOut: []byte{0x00, 0x00},
		},
	}

	for _, tc := range tcs {
		t.Run(fmt.Sprintf("in=%#v", tc.in), func(t *testing.T) {
			r := require.New(t)

			v, err := CalculateBytesBE(tc.in)
			r.NoError(err)
			r.Equal(tc.expOut, v)
		})
	}
}

func TestVerifyBytesLE(t *testing.T) {
	type testCase struct {
		inPayload []byte
		inCRC16   []byte
		expError  error
	}

	tcs := []testCase{
		{
			inPayload: []byte{0xC6, 0xCE, 0xA2, 0x03},
			inCRC16:   []byte{0xB4, 0xE2},
		},
		{
			inPayload: []byte{},
			inCRC16:   []byte{0x00, 0x00},
		},
		{
			inPayload: []byte{0x74, 0x65, 0x73, 0x74, 0x2b, 0x69, 0x6e, 0x70, 0x75, 0x74},
			inCRC16:   []byte{0x0, 0xff},
			expError:  ErrIncorrectCRC,
		},
	}

	for _, tc := range tcs {
		t.Run(fmt.Sprintf("in=%#v", tc.inPayload), func(t *testing.T) {
			r := require.New(t)

			err := VerifyBytesLE(tc.inPayload, tc.inCRC16)
			if tc.expError == nil {
				r.NoError(err)
			} else {
				r.Equal(tc.expError, err)
			}
		})
	}
}

func TestVerifyBytesbe(t *testing.T) {
	type testCase struct {
		inPayload []byte
		inCRC16   []byte
		expError  error
	}

	tcs := []testCase{
		{
			inPayload: []byte{0xC6, 0xCE, 0xA2, 0x03},
			inCRC16:   []byte{0xE2, 0xB4},
		},
		{
			inPayload: []byte{},
			inCRC16:   []byte{0x00, 0x00},
		},
		{
			inPayload: []byte{0x74, 0x65, 0x73, 0x74, 0x2b, 0x69, 0x6e, 0x70, 0x75, 0x74},
			inCRC16:   []byte{0x0, 0xff},
			expError:  ErrIncorrectCRC,
		},
	}

	for _, tc := range tcs {
		t.Run(fmt.Sprintf("in=%#v", tc.inPayload), func(t *testing.T) {
			r := require.New(t)

			err := VerifyBytesBE(tc.inPayload, tc.inCRC16)
			if tc.expError == nil {
				r.NoError(err)
			} else {
				r.Equal(tc.expError, err)
			}
		})
	}
}

func TestVerifyTrailingBytesLE(t *testing.T) {
	type testCase struct {
		in       []byte
		expError error
	}

	tcs := []testCase{
		{
			in: []byte{0xC6, 0xCE, 0xA2, 0x03, 0xB4, 0xE2},
		},
		{
			in: []byte{0x00, 0x00},
		},
		{
			in:       []byte{0x74, 0x65, 0x73, 0x74, 0x2b, 0x69, 0x6e, 0x70, 0x75, 0x74, 0x0, 0xff},
			expError: ErrIncorrectCRC,
		},
		{
			in:       []byte{},
			expError: errors.New("incorrect input length: should be 2 bytes at least while 0 provided"),
		},
		{
			in:       []byte{0x1},
			expError: errors.New("incorrect input length: should be 2 bytes at least while 1 provided"),
		},
	}

	for _, tc := range tcs {
		t.Run(fmt.Sprintf("in=%#v", tc.in), func(t *testing.T) {
			r := require.New(t)

			err := VerifyTrailingBytesLE(tc.in)
			if tc.expError == nil {
				r.NoError(err)
			} else {
				r.Error(err)
				r.Equal(tc.expError.Error(), err.Error())
			}
		})
	}
}

func TestVerifyTrailingBytesBE(t *testing.T) {
	type testCase struct {
		in       []byte
		expError error
	}

	tcs := []testCase{
		{
			in: []byte{0xC6, 0xCE, 0xA2, 0x03, 0xE2, 0xB4},
		},
		{
			in: []byte{0x00, 0x00},
		},
		{
			in:       []byte{0x74, 0x65, 0x73, 0x74, 0x2b, 0x69, 0x6e, 0x70, 0x75, 0x74, 0x0, 0xff},
			expError: ErrIncorrectCRC,
		},
		{
			in:       []byte{},
			expError: errors.New("incorrect input length: should be 2 bytes at least while 0 provided"),
		},
		{
			in:       []byte{0x1},
			expError: errors.New("incorrect input length: should be 2 bytes at least while 1 provided"),
		},
	}

	for _, tc := range tcs {
		t.Run(fmt.Sprintf("in=%#v", tc.in), func(t *testing.T) {
			r := require.New(t)

			err := VerifyTrailingBytesBE(tc.in)
			if tc.expError == nil {
				r.NoError(err)
			} else {
				r.Error(err)
				r.Equal(tc.expError.Error(), err.Error())
			}
		})
	}
}

func TestSignBytesLE(t *testing.T) {
	r := require.New(t)

	signed, err := SignBytesLE([]byte{0xC6, 0xCE, 0xA2, 0x03})
	r.NoError(err)
	r.Equal([]byte{0xC6, 0xCE, 0xA2, 0x03, 0xB4, 0xE2}, signed)

	err = VerifyTrailingBytesLE(signed)
	r.NoError(err)
}

func TestSignBytesBE(t *testing.T) {
	r := require.New(t)

	signed, err := SignBytesBE([]byte{0xC6, 0xCE, 0xA2, 0x03})
	r.NoError(err)
	r.Equal([]byte{0xC6, 0xCE, 0xA2, 0x03, 0xE2, 0xB4}, signed)

	err = VerifyTrailingBytesBE(signed)
	r.NoError(err)
}
