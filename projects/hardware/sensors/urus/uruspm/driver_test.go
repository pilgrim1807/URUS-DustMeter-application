package uruspm

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/devices/urus/uruspm"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/modbus"
)

func TestAll(t *testing.T) {
	r := require.New(t)

	clientM := modbus.NewMock()
	defer clientM.AssertExpectations(t)

	// valid data
	registersData := uruspm.Data{
		Bins: [24]uint16{
			1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24,
		},
		Bin1Mtof:              26,
		Bin3Mtof:              24,
		Bin5Mtof:              40,
		Bin7Mtof:              46,
		SamplingPeriod:        259,
		SampleFlowRate:        476,
		Temperature:           27413,
		Humidity:              11284,
		PMA:                   3.822920083999634,
		PMB:                   9.988421440124512,
		PMC:                   33.59467315673828,
		RejectCountGlitch:     56,
		RejectCountLongTof:    34,
		RejectCountRatio:      369,
		RejectCountOutOfRange: 17,
		FanRevCount:           192,
		LaserStatus:           592,
		RawPM10:               1.0,
		RawPM25:               2.0,
	}

	expOut := data.Values{
		ChannelBin0:                  1,
		ChannelBin1:                  2,
		ChannelBin2:                  3,
		ChannelBin3:                  4,
		ChannelBin4:                  5,
		ChannelBin5:                  6,
		ChannelBin6:                  7,
		ChannelBin7:                  8,
		ChannelBin8:                  9,
		ChannelBin9:                  10,
		ChannelBin10:                 11,
		ChannelBin11:                 12,
		ChannelBin12:                 13,
		ChannelBin13:                 14,
		ChannelBin14:                 15,
		ChannelBin15:                 16,
		ChannelBin16:                 17,
		ChannelBin17:                 18,
		ChannelBin18:                 19,
		ChannelBin19:                 20,
		ChannelBin20:                 21,
		ChannelBin21:                 22,
		ChannelBin22:                 23,
		ChannelBin23:                 24,
		ChannelBin1Mtof:              26,
		ChannelBin3Mtof:              24,
		ChannelBin5Mtof:              40,
		ChannelBin7Mtof:              46,
		ChannelSamplingPeriod:        259,
		ChannelSampleFlowRate:        476,
		ChannelTemperature:           28.201724269474326,
		ChannelHumidity:              17.21828030823224,
		ChannelPMA:                   3822.920083999634,
		ChannelPMB:                   9988.421440124512,
		ChannelPMC:                   33594.67315673828,
		ChannelRejectCountGlitch:     56,
		ChannelRejectCountLongTof:    34,
		ChannelRejectCountRatio:      369,
		ChannelRejectCountOutOfRange: 17,
		ChannelFanRevCount:           192,
		ChannelLaserStatus:           592,
		ChannelRawPM10:               1000.0,
		ChannelRawPM25:               2000.0,
	}

	statusResp := []byte{1}

	resp, err := registersData.MarshalBinary()
	r.NoError(err)

	clientM.On("ReadInputStatus", uint8(1), uint16(0), uint16(1)).Return(statusResp, nil).Once()
	clientM.On("ReadInputRegisters", uint8(1), uint16(0), uint16(51)).Return(resp, nil).Once()

	drv, err := New(1, clientM)
	r.NoError(err)

	out, err := drv.Poll(context.Background())
	r.NoError(err)
	r.Equal(expOut, out)
	r.ElementsMatch(drv.OutputChannels(), lo.Keys(out))

}

func TestDataTimeout(t *testing.T) {
	r := require.New(t)

	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	transactionM := serial.NewTransactionReadWriterMock()
	defer transactionM.AssertExpectations(t)

	// data timeout
	portM.On("Transaction").Return(transactionM, nil).Once()
	transactionM.On("Write", []byte{0x1, 0x2, 0x0, 0x0, 0x0, 0x1, 0xb9, 0xca}).Return(nil).Once()
	transactionM.On("Read").
		Run(func(args mock.Arguments) {
			time.Sleep(1200 * time.Millisecond)
		}).
		Return([]byte(nil), nil).Once()

	client := modbus.NewRTUClient(portM)

	drv, err := New(1, client)
	r.NoError(err)

	_, err = drv.Poll(ctx)
	r.EqualError(err, "failed to read input status: context canceled: context deadline exceeded")
}
