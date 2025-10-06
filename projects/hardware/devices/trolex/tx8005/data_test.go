package tx8005

import (
	"io"
	"testing"

	"github.com/pkg/errors"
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
			name: "valid data",
			in: []byte{
				0x1f, 0x45, // 8005
				0x0, 0x1, // v 1.3.0
				0x0, 0x3, //
				0x0, 0x0, //
				0x30, 0x32, // 0220802989
				0x32, 0x30, //
				0x38, 0x30, //
				0x32, 0x39, //
				0x38, 0x39, //
				0x0, 0x1b, // bin0
				0x0, 0x1, // bin1
				0x0, 0x1, // bin2
				0x0, 0x0, // bin3
				0x0, 0x0, // bin4
				0x0, 0x0, // bin5
				0x0, 0x0, // bin6
				0x0, 0x0, // bin7
				0x0, 0x0, // bin8
				0x0, 0x0, // bin9
				0x0, 0x0, // bin10
				0x0, 0x0, // bin11
				0x0, 0x0, // bin12
				0x0, 0x0, // bin13
				0x0, 0x0, // bin14
				0x0, 0x0, // bin15
				0x0, 0x0, // bin16
				0x0, 0x0, // bin17
				0x0, 0x0, // bin18
				0x0, 0x0, // bin19
				0x0, 0x0, // bin20
				0x0, 0x0, // bin21
				0x0, 0x0, // bin22
				0x0, 0x0, // bin23
				0x0, 0x2e, // sampling period
				0x2, 0xf7, // sample flow rate
				0xc, 0x6a, // sensor temperature
				0x3, 0x5f, // sensor humidity
				0x3f, 0x12, // pm a size lo
				0xe5, 0xb7, // pm a size hi
				0x3f, 0x20, // pm b size lo
				0xe8, 0x72, // pm b size hi
				0x3f, 0x21, // pm c size lo
				0x6, 0xf6, // pm  c size hi
				0x3f, 0x21, // pm d size lo
				0x7, 0x41, // pm d size hi
				0x3f, 0x21, // tsp lo
				0x7, 0x43, // tsp hi
				0x3b, 0x88, // pm a avg 1 lo
				0x88, 0x89, // pm a avg 1 hi
				0x3e, 0x88, // pm b avg 1 lo
				0xf5, 0xc2, // pm b avg 1 hi
				0x3e, 0xd7, // pm c avg 1 lo
				0xe4, 0xb2, // pm c avg 1 hi
				0x3f, 0x11, // pm d avg 1 lo
				0xb4, 0xe8, // pm d avg 1 hi
				0x3f, 0x13, // tsp avg 1 lo
				0xa0, 0x6d, // tsp avg 1 hi
				0x3c, 0xb4, // pm a avg 2 lo
				0xe8, 0x4, // pm a avg 2 hi
				0x3e, 0xa7, // pm b avg 2 lo
				0xc0, 0x4f, // pm b avg 2 hi
				0x3e, 0xfa, // pm c avg 2 lo
				0x98, 0x7a, // pm c avg 2 hi
				0x3f, 0x2e, // pm d avg 2 lo
				0xb1, 0x84, // pm d avg 2 hi
				0x3f, 0x3f, // tsp avg 2 lo
				0x7, 0xfc, // tsp avg 2 hi
				0x2e, 0x97, // air xd power supply voltage
				0x0, 0x4b, // laser current
				0x0, 0x30, // fan current
				0x0, 0x0, // status register
			},
			expOut: Data{
				ProductTXNumber: 8005,
				FirmwareVersion: FirmwareVersion{1, 3, 0},
				SerialNumber:    "0220802989",
				Bins: [24]uint16{
					0x1b,
					0x1,
					0x1,
				},
				SamplingPeriod:                  46,
				SampleFlowRate:                  759,
				SensorTemperature:               3178,
				SensorHumidity:                  863,
				PMSizeA:                         0.5738177,
				PMSizeB:                         0.62854683,
				PMSizeC:                         0.62901247,
				PMSizeD:                         0.62901694,
				TotalSuspendedParticles:         0.62901706,
				PMAverageA1:                     0.004166667,
				PMAverageB1:                     0.26749998,
				PMAverageC1:                     0.42166668,
				PMAverageD1:                     0.56916666,
				TotalSuspendedParticlesAverage1: 0.57666665,
				PMAverageA2:                     0.02208329,
				PMAverageB2:                     0.32763907,
				PMAverageC2:                     0.48944455,
				PMAverageD2:                     0.6823962,
				TotalSuspendedParticlesAverage2: 0.7462156,
				AirXDSupplyVoltage:              0x2e97,
				LaserCurrent:                    0x4b,
				FanCurrent:                      0x30,
				StatusRegister:                  0x0,
			},
		},
		{
			name:   "invalid device id",
			in:     []byte{0x1f, 0x46},
			expErr: errors.New("invalid device id"),
		},
		{
			name:   "truncated data",
			in:     []byte{0x1f, 0x45, 0x0, 0x1, 0x0, 0x3, 0x0, 0x0, 0x30, 0x32, 0x32, 0x30, 0x38, 0x30, 0x32, 0x39, 0x38, 0x39},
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

func TestMarshalDeviceSN(t *testing.T) {
	r := require.New(t)

	// valid s/n
	data := Data{
		SerialNumber: "1234567890",
	}
	_, err := data.MarshalBinary()
	r.NoError(err)

	// empty s/n
	data = Data{}
	_, err = data.MarshalBinary()
	r.EqualError(err, "serial number must be 10 bytes long")

	// s/n too long
	data = Data{
		SerialNumber: "12345678901",
	}
	_, err = data.MarshalBinary()
	r.EqualError(err, "serial number must be 10 bytes long")

	// unicode chars
	data = Data{
		SerialNumber: "БЛАБЛАБЛА",
	}
	_, err = data.MarshalBinary()
	r.EqualError(err, "serial number must be ASCII string")
}
