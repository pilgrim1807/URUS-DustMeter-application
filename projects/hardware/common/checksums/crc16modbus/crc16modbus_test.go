package crc16modbus

import (
	"errors"
	"fmt"
	"testing"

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

	// Technically there's no case to simulate failure since all of them could happen
	// during memory corruption or lack of memory so that's why it's not covered however
	// CalculateUint16() could return error and should be handled properly.
	tcs := []testCase{
		{
			in:     []byte{0x12, 0x34, 0x56},
			expOut: 15175,
		},
		{
			in:     []byte{0x74, 0x65, 0x73, 0x74, 0x2b, 0x69, 0x6e, 0x70, 0x75, 0x74},
			expOut: 2998,
		},
		{
			in:     []byte{},
			expOut: 65535,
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

	// Technically there's no case to simulate failure since all of them could happen
	// during memory corruption or lack of memory so that's why it's not covered however
	// CalculateBytesLE() could return error and should be handled properly.
	tcs := []testCase{
		{
			in:     []byte{0x12, 0x34, 0x56},
			expOut: []byte{0x47, 0x3b},
		},
		{
			in:     []byte{0x74, 0x65, 0x73, 0x74, 0x2b, 0x69, 0x6e, 0x70, 0x75, 0x74},
			expOut: []byte{0xb6, 0x0b},
		},
		{
			in:     []byte{},
			expOut: []byte{0xff, 0xff},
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

func TestVerifyBytesLE(t *testing.T) {
	type testCase struct {
		inPayload []byte
		inCRC16   []byte
		expError  error
	}

	tcs := []testCase{
		{
			inPayload: []byte{0x12, 0x34, 0x56},
			inCRC16:   []byte{0x47, 0x3b},
		},
		{
			inPayload: []byte{0x74, 0x65, 0x73, 0x74, 0x2b, 0x69, 0x6e, 0x70, 0x75, 0x74},
			inCRC16:   []byte{0xb6, 0x0b},
		},
		{
			inPayload: []byte{},
			inCRC16:   []byte{0xff, 0xff},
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

func TestVerifyTrailingBytesLE(t *testing.T) {
	type testCase struct {
		in       []byte
		expError error
	}

	tcs := []testCase{
		{
			in: []byte{0x12, 0x34, 0x56, 0x47, 0x3b},
		},
		{
			in: []byte{0x74, 0x65, 0x73, 0x74, 0x2b, 0x69, 0x6e, 0x70, 0x75, 0x74, 0xb6, 0x0b},
		},
		{
			in: []byte{0xff, 0xff},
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

func TestSignBytesLE(t *testing.T) {
	r := require.New(t)

	signed, err := SignBytesLE([]byte{0x1, 0xb, 0xc})
	r.NoError(err)
	r.Equal([]byte{0x1, 0xb, 0xc, 0x27, 0x35}, signed)

	err = VerifyTrailingBytesLE(signed)
	r.NoError(err)
}
