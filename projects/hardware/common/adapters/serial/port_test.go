package serial

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	sp "go.bug.st/serial"
)

func TestMkParityMode(t *testing.T) {
	type testCase struct {
		name     string
		in       ParityMode
		expOut   sp.Parity
		expError error
	}

	tcs := []testCase{
		{
			name:   "even parity mode",
			in:     ParityModeEven,
			expOut: sp.EvenParity,
		},
		{
			name:   "none parity mode",
			in:     ParityModeNone,
			expOut: sp.NoParity,
		},
		{
			name:   "odd parity mode",
			in:     ParityModeOdd,
			expOut: sp.OddParity,
		},
		{
			name:     "unknown parity mode",
			in:       ParityMode("blah"),
			expError: errors.New("unexpected parity mode: blah"),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			v, err := mkParityMode(tc.in)
			if tc.expError != nil {
				r.Error(err)
				r.Equal(tc.expError.Error(), err.Error())
			} else {
				r.NoError(err)
				r.Equal(tc.expOut, v)
			}
		})
	}
}

func TestMkStopBits(t *testing.T) {
	type testCase struct {
		name     string
		in       StopBits
		expOut   sp.StopBits
		expError error
	}

	tcs := []testCase{
		{
			name:   "1 stop bit",
			in:     StopBits1,
			expOut: sp.OneStopBit,
		},
		{
			name:     "unknown stop bit",
			in:       StopBits(255),
			expError: errors.New("unexpected stop bits: 255"),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			v, err := mkStopBits(tc.in)
			if tc.expError != nil {
				r.Error(err)
				r.Equal(tc.expError.Error(), err.Error())
			} else {
				r.NoError(err)
				r.Equal(tc.expOut, v)
			}
		})
	}
}
