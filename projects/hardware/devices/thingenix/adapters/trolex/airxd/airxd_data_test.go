package airxd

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
				0x02, 0x01, // bin0
				0x04, 0x03, // bin1
				0x06, 0x05, // bin2
				0x08, 0x07, // bin3
				0x02, 0x01, // bin4
				0x04, 0x03, // bin5
				0x06, 0x05, // bin6
				0x08, 0x07, // bin7
				0x02, 0x01, // bin8
				0x04, 0x03, // bin9
				0x06, 0x05, // bin10
				0x08, 0x07, // bin11
				0x02, 0x01, // bin12
				0x04, 0x03, // bin13
				0x06, 0x05, // bin14
				0x08, 0x07, // bin15
				0x02, 0x01, // bin16
				0x04, 0x03, // bin17
				0x06, 0x05, // bin18
				0x08, 0x07, // bin19
				0x02, 0x01, // bin20
				0x04, 0x03, // bin21
				0x06, 0x05, // bin22
				0x08, 0x07, // bin23

				0x34, 0x12, // sampling period
				0x56, 0x35, // sample flow rate
				0x03, 0x02, // sensor temperature
				0x04, 0x01, // sensor humidity

				0x04, 0x03, 0x02, 0x01, // PM1
				0x05, 0x04, 0x03, 0x02, // PM2.5
				0x06, 0x05, 0x04, 0x03, // PM4.5
				0x07, 0x06, 0x05, 0x04, // PM10

				0x04, 0x03, 0x02, 0x01, // total suspended Particulates
				0x05, 0x03, // supply voltage
				0x07, 0x04, // laser current
				0x04, 0x02, // fan current

				0x47, 0x01, // status register

			},
			expRes: Data{
				Counts: [24]uint16{
					0x0102,
					0x0304,
					0x0506,
					0x0708,
					0x0102,
					0x0304,
					0x0506,
					0x0708,
					0x0102,
					0x0304,
					0x0506,
					0x0708,
					0x0102,
					0x0304,
					0x0506,
					0x0708,
					0x0102,
					0x0304,
					0x0506,
					0x0708,
					0x0102,
					0x0304,
					0x0506,
					0x0708,
				},
				SamplingPeriodRaw:             0x1234,
				SampleFlowRateRaw:             0x3556,
				TemperatureRaw:                0x0203,
				HumidityRaw:                   0x0104,
				PMASizeRaw:                    0x01020304,
				PMBSizeRaw:                    0x02030405,
				PMCSizeRaw:                    0x03040506,
				PMDSizeRaw:                    0x04050607,
				TotalSuspendedParticulatesRaw: 0x01020304,
				SupplyVoltageRaw:              0x0305,
				LaserCurrentRaw:               0x0407,
				FanCurrentRaw:                 0x0204,
				Status:                        0x0147,
			},
		},
		{
			name: "short input",

			in:     []byte{0x12, 0x02},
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

func TestDataNormalizations(t *testing.T) {
	d := Data{
		Counts:                        [24]uint16{},
		SamplingPeriodRaw:             123,
		SampleFlowRateRaw:             321,
		TemperatureRaw:                -50,
		HumidityRaw:                   7000,
		PMASizeRaw:                    1234,
		PMBSizeRaw:                    2345,
		PMCSizeRaw:                    3456,
		PMDSizeRaw:                    4567,
		TotalSuspendedParticulatesRaw: 1212,
		SupplyVoltageRaw:              2001,
		LaserCurrentRaw:               200,
		FanCurrentRaw:                 300,
		Status:                        0,
	}

	r := require.New(t)

	r.Equal(1.23, d.GetSamplingPeriodNormalized(), "GetSamplingPeriodNormalized")
	r.Equal(3.21, d.GetSampleFlowRateNormalized(), "GetSampleFlowRateNormalized")
	r.Equal(-0.5, d.GetTemperatureNormalized(), "GetTemperatureNormalized")
	r.Equal(70.0, d.GetHumidityNormalized(), "GetHumidityNormalized")
	r.Equal(12.34, d.GetPMASizeNormalized(), "GetPMASizeNormalized")
	r.Equal(23.45, d.GetPMBSizeNormalized(), "GetPMBSizeNormalized")
	r.Equal(34.56, d.GetPMCSizeNormalized(), "GetPMCSizeNormalized")
	r.Equal(45.67, d.GetPMDSizeNormalized(), "GetPMDSizeNormalized")
	r.Equal(12.12, d.GetTotalSuspendedParticulatesNormalized(), "GetTotalSuspendedParticulatesNormalized")
	r.Equal(2.001, d.GetSupplyVoltageNormalized(), "GetSupplyVoltageNormalized")
	r.Equal(200.0, d.GetLaserCurrentNormalized(), "GetLaserCurrentNormalized")
	r.Equal(300.0, d.GetFanCurrentNormalized(), "GetFanCurrentNormalized")
}
