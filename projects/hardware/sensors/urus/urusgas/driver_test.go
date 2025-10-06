package urusgas

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/sensors/modbus"
)

func TestAll(t *testing.T) {
	r := require.New(t)

	clientM := modbus.NewMock()
	defer clientM.AssertExpectations(t)

	clientM.On(
		"ReadHoldingRegisters",
		uint8(1),
		uint16(0),
		uint16(1),
	).Return([]byte{0, 123}, nil).Once()

	clientM.On(
		"ReadHoldingRegisters",
		uint8(1),
		uint16(0x12),
		uint16(1),
	).Return([]byte{0, 55}, nil).Once()

	drv, err := New(1, clientM)
	r.NoError(err)

	out, err := drv.Poll(context.Background())
	r.NoError(err)
	r.Equal(data.Values{
		"value":     123,
		"value_adc": 55,
	}, out)

	r.Equal([]schema.Channel{
		"value",
		"value_adc",
	}, drv.OutputChannels())
}
