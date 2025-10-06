package dust

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/common/checksums/crc16modbus"
	"urus.city/projects/hardware/devices/thingenix/dust"
	"urus.city/projects/hardware/engine/data"
	channels "urus.city/projects/hardware/sensors/thingenix/decoders/dust"
)

func TestDustSensor(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	transactionM := serial.NewTransactionReadWriterMock()
	defer transactionM.AssertExpectations(t)

	reponseData := dust.Data{
		StatusCode: 1,
		Bins: [24]uint16{
			0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23,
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
	}

	setupPortMockResponse(r, portM, transactionM, reponseData)

	drv, err := New(portM)
	r.NoError(err)

	readings, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		channels.ChannelStatus:                1,
		channels.ChannelBin0:                  0,
		channels.ChannelBin1:                  1,
		channels.ChannelBin2:                  2,
		channels.ChannelBin3:                  3,
		channels.ChannelBin4:                  4,
		channels.ChannelBin5:                  5,
		channels.ChannelBin6:                  6,
		channels.ChannelBin7:                  7,
		channels.ChannelBin8:                  8,
		channels.ChannelBin9:                  9,
		channels.ChannelBin10:                 10,
		channels.ChannelBin11:                 11,
		channels.ChannelBin12:                 12,
		channels.ChannelBin13:                 13,
		channels.ChannelBin14:                 14,
		channels.ChannelBin15:                 15,
		channels.ChannelBin16:                 16,
		channels.ChannelBin17:                 17,
		channels.ChannelBin18:                 18,
		channels.ChannelBin19:                 19,
		channels.ChannelBin20:                 20,
		channels.ChannelBin21:                 21,
		channels.ChannelBin22:                 22,
		channels.ChannelBin23:                 23,
		channels.ChannelBin1MToF:              32,
		channels.ChannelBin3MToF:              49,
		channels.ChannelBin5MToF:              40,
		channels.ChannelBin7MToF:              48,
		channels.ChannelSamplingPeriod:        1000,
		channels.ChannelSampleFlowRate:        306,
		channels.ChannelTemperature:           26.9,
		channels.ChannelHumidity:              34.8,
		channels.ChannelPM1:                   float64(float32(0.7401021)),
		channels.ChannelPM25:                  float64(float32(3.3459132)),
		channels.ChannelPM10:                  float64(float32(12.9336605)),
		channels.ChannelRejectCountGlitch:     5,
		channels.ChannelRejectCountTOF:        10,
		channels.ChannelRejectCountRatio:      209,
		channels.ChannelRejectCountOutOfRange: 17,
		channels.ChannelFanRevCount:           32,
		channels.ChannelLaserStatus:           0x269,
	}, readings)
}

func setupPortMockResponse(r *require.Assertions, portM *serial.Mock, transactionM *serial.TransactionReadWriterMock, data dust.Data) {
	resp, err := data.MarshalBinary()
	r.NoError(err)

	resp = append([]byte{0x4f, 0x2, byte(len(resp))}, resp...)
	resp, err = crc16modbus.SignBytesLE(resp)
	r.NoError(err)

	portM.On("Transaction").Return(transactionM, nil).Once()
	transactionM.On("Write", []byte{0x4f, 0x2, 0x0, 0x41, 0x77}).Return(nil).Once()
	transactionM.On("Read").Return(resp, nil).Once()
}
