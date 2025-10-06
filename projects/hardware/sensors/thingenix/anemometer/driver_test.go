package anemometer

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/adapters/serial"
	crc "urus.city/projects/hardware/common/checksums/crc16modbus"
	"urus.city/projects/hardware/devices/thingenix/anemometer"
	"urus.city/projects/hardware/engine/data"
	channels "urus.city/projects/hardware/sensors/thingenix/decoders/anemometer"
)

func TestSensor(t *testing.T) {
	r := require.New(t)

	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	transactionM := serial.NewTransactionReadWriterMock()
	defer transactionM.AssertExpectations(t)

	responseData := anemometer.Data{
		WindSpeed:     1000,
		WindDirection: 180,
	}

	resp, err := responseData.MarshalBinary()
	r.NoError(err)

	resp = append([]byte{0x4f, 0x2, byte(len(resp))}, resp...)
	resp, err = crc.SignBytesLE(resp)
	r.NoError(err)

	portM.On("Transaction").Return(transactionM, nil).Once()
	transactionM.On("Write", []byte{0x4f, 0x02, 0x00, 0x41, 0x77}).Return(nil).Once()
	transactionM.On("Read").Return(resp, nil).Once()

	drv, err := New(portM, 0)
	r.NoError(err)

	readings, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		channels.ChannelWindSpeed:     10,
		channels.ChannelWindDirection: 180,
	}, readings)
}
