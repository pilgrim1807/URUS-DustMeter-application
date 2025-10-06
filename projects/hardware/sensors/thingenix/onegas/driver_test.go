package onegas

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/common/adapters/serial"

	crc "urus.city/projects/hardware/common/checksums/crc16modbus"
	gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"
	"urus.city/projects/hardware/devices/thingenix/onegas"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	channels "urus.city/projects/hardware/sensors/thingenix/decoders/onegas"
)

func TestSimplePoll(t *testing.T) {
	r := require.New(t)

	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	transactionM := serial.NewTransactionReadWriterMock()
	defer transactionM.AssertExpectations(t)

	responseData := onegas.Data{
		TemperatureRaw: 2534,
		GasType:        gt.GasTypeCO2,
		GasValueRaw:    32000,
	}

	setupPortMockResponse(r, portM, transactionM, responseData)

	drv, err := New(portM, false)
	r.NoError(err)

	readings, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		channels.ChannelTemperature: 25.34,
		channels.ChannelGasCO2:      320,
	}, readings)
}

func TestExtendedPoll(t *testing.T) {
	r := require.New(t)

	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	transactionM := serial.NewTransactionReadWriterMock()
	defer transactionM.AssertExpectations(t)

	responseData := onegas.DataExt{
		TemperatureRaw:  2534,
		GasType:         gt.GasTypeCO2,
		GasValueRaw:     32000,
		GasValueMgM3Raw: 55555,
	}

	setupPortMockResponseExt(r, portM, transactionM, responseData)

	drv, err := New(portM, true)
	r.NoError(err)

	readings, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		channels.ChannelTemperature: 25.34,
		channels.ChannelGasCO2:      320,
		channels.ChannelGasCO2MgM3:  555.55,
	}, readings)
}

func TestInvalidSensorData(t *testing.T) {
	r := require.New(t)

	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	transactionM := serial.NewTransactionReadWriterMock()
	defer transactionM.AssertExpectations(t)

	responseData := onegas.Data{
		TemperatureRaw: 7100, // 71 C with 70 max
		GasType:        gt.GasTypeCO2,
		GasValueRaw:    10000001, // 100000.01 with 100000 max
	}

	setupPortMockResponse(r, portM, transactionM, responseData)

	drv, err := New(portM, false)
	r.NoError(err)

	readings, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{}, readings)
}

func TestOutputChanels(t *testing.T) {
	r := require.New(t)

	expChannels := []schema.Channel{
		channels.ChannelTemperature,
		channels.ChannelGasNH3,
		channels.ChannelGasSO2,
		channels.ChannelGasCH2O,
		channels.ChannelGasHCL,
		channels.ChannelGasCO,
		channels.ChannelGasCO2,
		channels.ChannelGasHF,
		channels.ChannelGasNO2,
		channels.ChannelGasH2S,
		channels.ChannelGasCH4,
		channels.ChannelGasCL2,
		channels.ChannelGasO3,
		channels.ChannelGasNO,
		channels.ChannelGasNoSensor,
	}

	drv, err := New(serial.NewMock(), false)
	r.NoError(err)
	r.ElementsMatch(expChannels, drv.OutputChannels())
}

func setupPortMockResponse(r *require.Assertions, portM *serial.Mock, transactionM *serial.TransactionReadWriterMock, data onegas.Data) {
	resp, err := data.MarshalBinary()
	r.NoError(err)

	resp = append([]byte{0x4f, 0x2, byte(len(resp))}, resp...)
	resp, err = crc.SignBytesLE(resp)
	r.NoError(err)

	portM.On("Transaction").Return(transactionM, nil).Once()
	transactionM.On("Write", []byte{0x4f, 0x02, 0x00, 0x41, 0x77}).Return(nil).Once()
	transactionM.On("Read").Return(resp, nil).Once()
}

func setupPortMockResponseExt(r *require.Assertions, portM *serial.Mock, transactionM *serial.TransactionReadWriterMock, data onegas.DataExt) {
	resp, err := data.MarshalBinary()
	r.NoError(err)

	resp = append([]byte{0x4f, 0x2, byte(len(resp))}, resp...)
	resp, err = crc.SignBytesLE(resp)
	r.NoError(err)

	portM.On("Transaction").Return(transactionM, nil).Once()

	transactionM.On("Write", []byte{0x4f, 0x00, 0x00, 0x40, 0x17}).Return(nil).Once()
	transactionM.On("Read").Return([]byte{0x4f, 0x00, 0x0c, 0x95, 0x00, 0x00, 0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x8, 0x61, 0x0e}, nil).Once()

	transactionM.On("Write", []byte{0x4f, 0x02, 0x00, 0x41, 0x77}).Return(nil).Once()
	transactionM.On("Read").Return(resp, nil).Once()
}
