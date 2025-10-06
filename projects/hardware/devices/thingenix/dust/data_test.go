package dust

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDataUnmarshalMarshal(t *testing.T) {
	cases := []struct {
		name string

		in     []byte
		expRes Data
		expErr error
	}{
		{
			name: "a-ok",
			in: []byte{
				0x1,      // Status
				0x1, 0x0, // Bin0
				0x2, 0x0, // Bin1
				0x3, 0x0, // Bin2
				0x4, 0x0, // Bin3
				0x5, 0x0, // Bin4
				0x6, 0x0, // Bin5
				0x7, 0x0, // Bin6
				0x8, 0x0, // Bin7
				0x9, 0x0, // Bin8
				0xa, 0x0, // Bin9
				0xb, 0x0, // Bin10
				0xc, 0x0, // Bin11
				0xd, 0x0, // Bin12
				0xe, 0x0, // Bin13
				0xf, 0x0, // Bin14
				0x10, 0x0, // Bin15
				0x11, 0x0, // Bin16
				0x12, 0x0, // Bin17
				0x13, 0x0, // Bin18
				0x14, 0x0, // Bin19
				0x15, 0x0, // Bin20
				0x16, 0x0, // Bin21
				0x17, 0x0, // Bin22
				0x18, 0x0, // Bin23
				0x20,      // Bin1MToF
				0x31,      // Bin3MToF
				0x28,      // Bin5MToF
				0x30,      // Bin7MToF
				0xe8, 0x3, // SamplingPeriod
				0x32, 0x1, // SampleFlowRate
				0xd, 0x1, // Temperature
				0x5c, 0x1, // Humidity
				0x55, 0x77, 0x3d, 0x3f, // PM1
				0x71, 0x23, 0x56, 0x40, // PM25
				0x46, 0xf0, 0x4e, 0x41, // PM10
				0x5, 0x0, // RejectCountGlitch
				0xa, 0x0, // RejectCountTOF
				0xd1, 0x0, // RejectCountRatio
				0x11, 0x0, // RejectCounttOutOfRange
				0x20, 0x0, // FanRevCount
				0x69, 0x2, // LaserStatus
			},
			expRes: Data{
				StatusCode: 1,
				Bins: [24]uint16{
					1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24,
				},
				Bin1MToF:              32,
				Bin3MToF:              49,
				Bin5MToF:              40,
				Bin7MToF:              48,
				SamplingPeriod:        1000,
				SampleFlowRate:        306,
				Temperature:           269,
				Humidity:              348,
				PM1:                   0.7401021,
				PM25:                  3.3459132,
				PM10:                  12.9336605,
				RejectCountGlitch:     5,
				RejectCountTOF:        10,
				RejectCountRatio:      209,
				RejectCountOutOfRange: 17,
				FanRevCount:           32,
				LaserStatus:           0x269,
			},
		},
		{
			name: "short input",

			in:     []byte{0x1},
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

			res := Data{}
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
