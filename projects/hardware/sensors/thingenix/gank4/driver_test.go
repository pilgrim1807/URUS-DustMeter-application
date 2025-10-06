package gank4

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/common/checksums/crc16modbus"
	"urus.city/projects/hardware/devices/thingenix/gank4"
	"urus.city/projects/hardware/engine/data"
)

func TestDriverAll(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	transactionM := serial.NewTransactionReadWriterMock()
	defer transactionM.AssertExpectations(t)

	responseData := gank4.Data{
		ResultCode:        16,
		PM1Total:          1,
		PM25Total:         2,
		PM10Total:         3,
		StatusRegister:    0x6100,
		PM1Average:        16,
		PM25Average:       32,
		PM10Average:       48,
		SensorTemperature: 6054,
		SensorHumidity:    1060,
		SampleFlowRate:    369,
		Bins: [24]uint16{
			1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24,
		},
		LaserStatus:    0x36,
		SamplingPeriod: 181,
	}

	setupPortMockResponse(r, portM, transactionM, responseData)

	drv, err := New(portM)
	r.NoError(err)

	readings, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		"result_code":      16,
		"pm1":              1,
		"pm2.5":            2,
		"pm10":             3,
		"status":           0x6100,
		"pm1_avg":          16,
		"pm2.5_avg":        32,
		"pm10_avg":         48,
		"temperature":      60.54,
		"humidity":         10.60,
		"sample_flow_rate": 3.69,
		"bin0":             1,
		"bin1":             2,
		"bin2":             3,
		"bin3":             4,
		"bin4":             5,
		"bin5":             6,
		"bin6":             7,
		"bin7":             8,
		"bin8":             9,
		"bin9":             10,
		"bin10":            11,
		"bin11":            12,
		"bin12":            13,
		"bin13":            14,
		"bin14":            15,
		"bin15":            16,
		"bin16":            17,
		"bin17":            18,
		"bin18":            19,
		"bin19":            20,
		"bin20":            21,
		"bin21":            22,
		"bin22":            23,
		"bin23":            24,
		"laser_status":     0x36,
		"sampling_period":  181,
	}, readings)
}

func setupPortMockResponse(r *require.Assertions, portM *serial.Mock, transactionM *serial.TransactionReadWriterMock, data gank4.Data) {
	resp, err := data.MarshalBinary()
	r.NoError(err)

	resp = append([]byte{0x4f, 0x2, byte(len(resp))}, resp...)
	resp, err = crc16modbus.SignBytesLE(resp)
	r.NoError(err)

	portM.On("Transaction").Return(transactionM, nil).Once()
	transactionM.On("Write", []byte{0x4f, 0x2, 0x0, 0x41, 0x77}).Return(nil).Once()
	transactionM.On("Read").Return(resp, nil).Once()
}
