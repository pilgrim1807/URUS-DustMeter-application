package commands

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/common/checksums/crc16modbus"
	gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"
	"urus.city/projects/hardware/devices/thingenix/onegas"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/thingenix"
	"urus.city/projects/hardware/sensors/thingenix/sensors"
)

func TestGetSensorReadings(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	txM := serial.NewTransactionReadWriterMock()
	defer txM.AssertExpectations(t)

	expDataRequest, err := crc16modbus.SignBytesLE(SensorReadingsRequest)
	r.NoError(err)

	response := onegas.Data{
		TemperatureRaw: 123,
		GasType:        gt.GasTypeCO2,
		GasValueRaw:    321,
	}
	body, err := response.MarshalBinary()
	r.NoError(err)

	responseRaw := mkRawResponse(r, SensorReadingsRequest, body)

	// data header

	portM.On("Transaction").Return(txM, nil).Once()
	txM.On("Write", expDataRequest).Return(nil).Once()
	txM.On("Read").Return(responseRaw, nil).Once()

	sensor := thingenix.New(portM)
	readings, err := GetSensorReadings(ctx, sensor, sensors.OneGas)
	r.NoError(err)
	r.Equal(data.Values{"CO2": 3.21, "temperature": 1.23}, readings)
}

func TestGetSensorReadingsExt(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	txM := serial.NewTransactionReadWriterMock()
	defer txM.AssertExpectations(t)

	expInfoRequest, err := crc16modbus.SignBytesLE(SensorInfoRequest)
	r.NoError(err)

	expDataRequest, err := crc16modbus.SignBytesLE(SensorReadingsRequest)
	r.NoError(err)

	infoResponse := sensors.SensorInfo{
		SensorType:         sensors.OneGasExtended,
		SensorCapabilities: 0x55, // just a random number
		SensorRunPeriod:    10,   // the same
		SensorSerialNumber: [8]byte{'1', '2', '3', '4', '5', '6', '7', '8'},
	}
	body, err := infoResponse.MarshalBinary()
	r.NoError(err)

	infoResponseRaw := mkRawResponse(r, SensorInfoRequest, body)
	r.NoError(err)

	dataResponse := onegas.DataExt{
		TemperatureRaw:  123,
		GasType:         gt.GasTypeCO2,
		GasValueRaw:     22,
		GasValueMgM3Raw: 33,
	}
	body, err = dataResponse.MarshalBinary()
	r.NoError(err)
	dataResponseRaw := mkRawResponse(r, SensorReadingsRequest, body)

	portM.On("Transaction").Return(txM, nil).Once()
	txM.On("Write", expInfoRequest).Return(nil).Once()
	txM.On("Read").Return(infoResponseRaw, nil).Once()
	txM.On("Write", expDataRequest).Return(nil).Once()
	txM.On("Read").Return(dataResponseRaw, nil).Once()

	sensor := thingenix.New(portM)
	readings, err := GetSensorReadingsExt(ctx, sensor)
	r.NoError(err)
	r.Equal(data.Values{"CO2": 0.22, "CO2_mgm3": 0.33, "temperature": 1.23}, readings)
}

func mkRawResponse(r *require.Assertions, request []byte, body []byte) []byte {
	header := []byte{0x4f, request[1]}
	response := append(header, uint8(len(body)))
	response = append(response, body...)
	response, err := crc16modbus.SignBytesLE(response)
	r.NoError(err)
	return response
}
