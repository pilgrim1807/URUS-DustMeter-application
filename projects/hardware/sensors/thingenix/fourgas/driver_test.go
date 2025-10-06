package fourgas

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/adapters/serial"
	crc "urus.city/projects/hardware/common/checksums/crc16modbus"
	gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"
	"urus.city/projects/hardware/devices/thingenix/fourgas"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	channels "urus.city/projects/hardware/sensors/thingenix/decoders/fourgas"
)

func TestSimpleSensor(t *testing.T) {
	r := require.New(t)

	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	transactionM := serial.NewTransactionReadWriterMock()
	defer transactionM.AssertExpectations(t)

	// a-ok
	responseData := fourgas.Data{
		TemperatureRaw: 2165,
		HumidityRaw:    3878,
		AtmPressureRaw: 9964079,
		GasReadings: [4]fourgas.GasReadingV1{
			{
				GasType:  gt.GasTypeHCl,
				ValueRaw: 1298,
			},
			{
				GasType:  gt.GasTypeCO2,
				ValueRaw: 120,
			},
			{
				GasType:  gt.GasTypeSO2,
				ValueRaw: 2,
			},
			{
				GasType:  gt.GasTypeCO,
				ValueRaw: 298,
			},
		},
	}

	setupPortMockResponse(r, portM, transactionM, responseData)

	drv, err := New(portM, false)
	r.NoError(err)

	readings, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		channels.ChannelTemperature: 21.65,
		channels.ChannelHumidity:    38.78,
		channels.ChannelPressure:    99640.79,
		channels.ChannelGasHCL:      12.98,
		channels.ChannelGasCO2:      1.2,
		channels.ChannelGasSO2:      0.02,
		channels.ChannelGasCO:       2.98,
	}, readings)

	// data filters
	responseData = fourgas.Data{
		TemperatureRaw: 7100,  // 71 C with 70 limit
		HumidityRaw:    15000, // 150 with 100 limit
		AtmPressureRaw: 80000,
		GasReadings: [4]fourgas.GasReadingV1{
			{
				GasType:  gt.GasTypeHCl,
				ValueRaw: 2100, // 210 with 20 limit
			},
			{
				GasType:  gt.GasTypeCO,
				ValueRaw: 21000, // 210 with 200 limit
			},
			{
				GasType:  gt.GasTypeCH2O,
				ValueRaw: 1100, // 11 with 10 limit
			},
			{
				GasType:  gt.GasTypeO3,
				ValueRaw: 600, // 6 with 5 limit
			},
		},
	}

	setupPortMockResponse(r, portM, transactionM, responseData)

	drv, err = New(portM, false)
	r.NoError(err)

	readings, err = drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{}, readings)
}

func TestExtendedSensor(t *testing.T) {
	r := require.New(t)

	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	transactionM := serial.NewTransactionReadWriterMock()
	defer transactionM.AssertExpectations(t)

	// a-ok
	responseData := fourgas.DataExt{
		TemperatureRaw: 2165,
		HumidityRaw:    3878,
		AtmPressureRaw: 9964079,
		GasReadings: [4]fourgas.GasReadingV1{
			{
				GasType:      gt.GasTypeHCl,
				ValueRaw:     1298,
				CurrentRaw:   321,
				ValueMgM3Raw: 123,
			},
			{
				GasType:      gt.GasTypeCO2,
				ValueRaw:     120,
				CurrentRaw:   1321,
				ValueMgM3Raw: 1123,
			},
			{
				GasType:      gt.GasTypeSO2,
				ValueRaw:     2,
				CurrentRaw:   2321,
				ValueMgM3Raw: 2123,
			},
			{
				GasType:      gt.GasTypeCO,
				ValueRaw:     298,
				CurrentRaw:   3321,
				ValueMgM3Raw: 3123,
			},
		},
	}

	setupPortMockResponseExt(r, portM, transactionM, 0x94, &responseData)

	drv, err := New(portM, true)
	r.NoError(err)

	readings, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		channels.ChannelTemperature:   21.65,
		channels.ChannelHumidity:      38.78,
		channels.ChannelPressure:      99640.79,
		channels.ChannelGasHCL:        12.98,
		channels.ChannelGasCO2:        1.2,
		channels.ChannelGasSO2:        0.02,
		channels.ChannelGasCO:         2.98,
		channels.ChannelGasHCLCurrent: 3.21,
		channels.ChannelGasCO2Current: 13.21,
		channels.ChannelGasSO2Current: 23.21,
		channels.ChannelGasCOCurrent:  33.21,
		channels.ChannelGasHCLMgM3:    1.23,
		channels.ChannelGasCO2MgM3:    11.23,
		channels.ChannelGasSO2MgM3:    21.23,
		channels.ChannelGasCOMgM3:     31.23,
	}, readings)
}

func TestExtendedSensorV2(t *testing.T) {
	r := require.New(t)

	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	transactionM := serial.NewTransactionReadWriterMock()
	defer transactionM.AssertExpectations(t)

	// a-ok
	responseData := fourgas.DataExt2{
		TemperatureRaw: 2165,
		HumidityRaw:    3878,
		AtmPressureRaw: 9964079,
		GasReadings: [4]fourgas.GasReadingV2{
			{
				GasType:      gt.GasTypeHCl,
				ValueRaw:     12.979999542236328,
				CurrentRaw:   3.2100000381469727,
				ValueMgM3Raw: 1.2300000190734863,
			},
			{
				GasType:      gt.GasTypeCO2,
				ValueRaw:     1.2000000476837158,
				CurrentRaw:   13.210000038146973,
				ValueMgM3Raw: 11.229999542236328,
			},
			{
				GasType:      gt.GasTypeSO2,
				ValueRaw:     0.019999999552965164,
				CurrentRaw:   23.209999084472656,
				ValueMgM3Raw: 21.229999542236328,
			},
			{
				GasType:      gt.GasTypeCO,
				ValueRaw:     2.9800000190734863,
				CurrentRaw:   33.209999084472656,
				ValueMgM3Raw: 31.229999542236328,
			},
		},
	}

	setupPortMockResponseExt(r, portM, transactionM, 0x91, &responseData)

	drv, err := New(portM, true)
	r.NoError(err)

	readings, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		channels.ChannelTemperature:   21.65,
		channels.ChannelHumidity:      38.78,
		channels.ChannelPressure:      99640.79,
		channels.ChannelGasHCL:        12.979999542236328,
		channels.ChannelGasCO2:        1.2000000476837158,
		channels.ChannelGasSO2:        0.019999999552965164,
		channels.ChannelGasCO:         2.9800000190734863,
		channels.ChannelGasHCLCurrent: 3.2100000381469727,
		channels.ChannelGasCO2Current: 13.210000038146973,
		channels.ChannelGasSO2Current: 23.209999084472656,
		channels.ChannelGasCOCurrent:  33.209999084472656,
		channels.ChannelGasHCLMgM3:    1.2300000190734863,
		channels.ChannelGasCO2MgM3:    11.229999542236328,
		channels.ChannelGasSO2MgM3:    21.229999542236328,
		channels.ChannelGasCOMgM3:     31.229999542236328,
	}, readings)
}

func TestChannels(t *testing.T) {
	r := require.New(t)

	// simple
	drv, err := New(serial.NewMock(), false)
	r.NoError(err)

	expChannels := []schema.Channel{
		channels.ChannelTemperature,
		channels.ChannelHumidity,
		channels.ChannelPressure,
		channels.ChannelGasCO2,
		channels.ChannelGasHF,
		channels.ChannelGasSO2,
		channels.ChannelGasNO,
		channels.ChannelGasH2S,
		channels.ChannelGasNH3,
		channels.ChannelGasCH4,
		channels.ChannelGasCO,
		channels.ChannelGasHCL,
		channels.ChannelGasCL2,
		channels.ChannelGasNO2,
		channels.ChannelGasO3,
		channels.ChannelGasCH2O,
		channels.ChannelGasNoSensor,
	}
	r.ElementsMatch(expChannels, drv.OutputChannels())

	// extended
	drv, err = New(serial.NewMock(), true)
	r.NoError(err)

	expChannels = []schema.Channel{
		channels.ChannelTemperature,
		channels.ChannelHumidity,
		channels.ChannelPressure,
		channels.ChannelGasCO2,
		channels.ChannelGasHF,
		channels.ChannelGasSO2,
		channels.ChannelGasNO,
		channels.ChannelGasH2S,
		channels.ChannelGasNH3,
		channels.ChannelGasCH4,
		channels.ChannelGasCO,
		channels.ChannelGasHCL,
		channels.ChannelGasCL2,
		channels.ChannelGasNO2,
		channels.ChannelGasO3,
		channels.ChannelGasCH2O,
		channels.ChannelGasCO2Current,
		channels.ChannelGasHFCurrent,
		channels.ChannelGasSO2Current,
		channels.ChannelGasNOCurrent,
		channels.ChannelGasH2SCurrent,
		channels.ChannelGasNH3Current,
		channels.ChannelGasCH4Current,
		channels.ChannelGasCOCurrent,
		channels.ChannelGasHCLCurrent,
		channels.ChannelGasCL2Current,
		channels.ChannelGasNO2Current,
		channels.ChannelGasO3Current,
		channels.ChannelGasCH2OCurrent,
		channels.ChannelGasCO2MgM3,
		channels.ChannelGasHFMgM3,
		channels.ChannelGasSO2MgM3,
		channels.ChannelGasNOMgM3,
		channels.ChannelGasH2SMgM3,
		channels.ChannelGasNH3MgM3,
		channels.ChannelGasCH4MgM3,
		channels.ChannelGasCOMgM3,
		channels.ChannelGasHCLMgM3,
		channels.ChannelGasCL2MgM3,
		channels.ChannelGasNO2MgM3,
		channels.ChannelGasO3MgM3,
		channels.ChannelGasCH2OMgM3,
		channels.ChannelGasNoSensor,
	}
	r.ElementsMatch(expChannels, drv.OutputChannels())

}

func setupPortMockResponse(r *require.Assertions, portM *serial.Mock, transactionM *serial.TransactionReadWriterMock, data fourgas.Data) {
	resp, err := data.MarshalBinary()
	r.NoError(err)

	resp = append([]byte{0x4f, 0x2, byte(len(resp))}, resp...)
	resp, err = crc.SignBytesLE(resp)
	r.NoError(err)

	portM.On("Transaction").Return(transactionM, nil).Once()
	transactionM.On("Write", []byte{0x4f, 0x02, 0x00, 0x41, 0x77}).Return(nil).Once()
	transactionM.On("Read").Return(resp, nil).Once()
}

func setupPortMockResponseExt(r *require.Assertions, portM *serial.Mock, transactionM *serial.TransactionReadWriterMock, deviceID byte, data DataMarshaler) {
	portM.On("Transaction").Return(transactionM, nil).Once()

	resp := []byte{0x4f, 0x00, 0x0c, deviceID, 0x00, 0x00, 0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x8}
	resp, err := crc.SignBytesLE(resp)
	r.NoError(err)

	transactionM.On("Write", []byte{0x4f, 0x00, 0x00, 0x40, 0x17}).Return(nil).Once()
	transactionM.On("Read").Return(resp, nil).Once()

	resp, err = data.MarshalBinary()
	r.NoError(err)

	resp = append([]byte{0x4f, 0x2, byte(len(resp))}, resp...)
	resp, err = crc.SignBytesLE(resp)
	r.NoError(err)

	transactionM.On("Write", []byte{0x4f, 0x02, 0x00, 0x41, 0x77}).Return(nil).Once()
	transactionM.On("Read").Return(resp, nil).Once()
}

type DataMarshaler interface {
	MarshalBinary() ([]byte, error)
}
