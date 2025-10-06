package stab4151

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/devices/stab/stab4151"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/modbus"
)

func TestPoll(t *testing.T) {
	r := require.New(t)
	addr := uint8(1)

	clientM := modbus.NewMock()
	defer clientM.AssertExpectations(t)

	regData := stab4151.Data{
		Oxygen:      10,
		Temperature: 24,
	}

	rawData, err := regData.MarshalBinary()
	r.NoError(err)

	clientM.
		On("ReadHoldingRegisters", addr, uint16(0), uint16(6)).
		Return(rawData, nil).Once()

	drv, err := New(addr, clientM)
	r.NoError(err)

	res, err := drv.Poll(context.Background())
	r.NoError(err)
	r.Equal(data.Values{
		"oxygen":      10,
		"temperature": 24,
	}, res)
	r.ElementsMatch(drv.OutputChannels(), lo.Keys(res))
}

func TestDataTimeout(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	transactionM := serial.NewTransactionReadWriterMock()
	defer transactionM.AssertExpectations(t)

	portM.On("Transaction").Return(transactionM, nil).Once()
	transactionM.On("Write", []byte{0x1, 0x3, 0x0, 0x0, 0x0, 0x06, 0xc5, 0xc8}).Return(nil).Once()
	transactionM.On("Read").
		After(1100*time.Millisecond).
		Return([]byte(nil), nil).Once()

	client := modbus.NewRTUClient(portM)
	drv, err := New(1, client)
	r.NoError(err)

	_, err = drv.Poll(ctx)
	r.ErrorIs(err, context.DeadlineExceeded)
}
