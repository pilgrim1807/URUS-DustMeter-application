package tx8005

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/devices/trolex/tx8005"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/modbus"
)

func TestPoll(t *testing.T) {
	r := require.New(t)

	clientM := modbus.NewMock()
	defer clientM.AssertExpectations(t)

	// valid data
	registersData := tx8005.Data{
		ProductTXNumber:                 8005,
		SerialNumber:                    "1234567890",
		SensorHumidity:                  863,
		TotalSuspendedParticles:         0.6290170550346375,
		AirXDSupplyVoltage:              11927,
		FanCurrent:                      48,
		SensorTemperature:               3178,
		LaserCurrent:                    75,
		PMSizeA:                         0.5738176703453064,
		PMSizeB:                         0.6285468339920044,
		PMSizeC:                         0.6290124654769897,
		PMSizeD:                         0.6290169358253479,
		PMAverageA1:                     0.004166666883975267,
		PMAverageB1:                     0.26749998331069946,
		PMAverageC1:                     0.42166668176651,
		PMAverageD1:                     0.5691666603088379,
		TotalSuspendedParticlesAverage1: 0.5766666531562805,
		PMAverageA2:                     0.022083289921283722,
		PMAverageB2:                     0.32763907313346863,
		PMAverageC2:                     0.4894445538520813,
		PMAverageD2:                     0.6823961734771729,
		TotalSuspendedParticlesAverage2: 0.7462155818939209,
		SampleFlowRate:                  759,
		SamplingPeriod:                  46,
		StatusRegister:                  0,
		Bins: [24]uint16{
			1,
			2,
			3,
			4,
			5,
			6,
			7,
			8,
			9,
			10,
			11,
			12,
			13,
			14,
			15,
			16,
			17,
			18,
			19,
			20,
			21,
			22,
			23,
			24,
		},
	}

	expOut := data.Values{
		ChannelSensorHumidity:     863,
		ChannelTSP:                0.6290170550346375,
		ChannelAirxdSupplyVoltage: 11.927,
		ChannelFanCurrent:         48,
		ChannelSensorTemperature:  31.78,
		ChannelLaserCurrent:       75,
		ChannelPMA:                0.5738176703453064,
		ChannelPMB:                0.6285468339920044,
		ChannelPMC:                0.6290124654769897,
		ChannelPMD:                0.6290169358253479,
		ChannelPMAAvg1:            0.004166666883975267,
		ChannelPMBAvg1:            0.26749998331069946,
		ChannelPMCAvg1:            0.42166668176651,
		ChannelPMDAvg1:            0.5691666603088379,
		ChannelTSPAvg1:            0.5766666531562805,
		ChannelPMAAvg2:            0.022083289921283722,
		ChannelPMBAvg2:            0.32763907313346863,
		ChannelPMCAvg2:            0.4894445538520813,
		ChannelPMDAvg2:            0.6823961734771729,
		ChannelTSPAvg2:            0.7462155818939209,
		ChannelSampleFlowRate:     759,
		ChannelSamplingPeriod:     46,
		ChannelStatusRegister:     0,
		ChannelBin0:               1,
		ChannelBin1:               2,
		ChannelBin2:               3,
		ChannelBin3:               4,
		ChannelBin4:               5,
		ChannelBin5:               6,
		ChannelBin6:               7,
		ChannelBin7:               8,
		ChannelBin8:               9,
		ChannelBin9:               10,
		ChannelBin10:              11,
		ChannelBin11:              12,
		ChannelBin12:              13,
		ChannelBin13:              14,
		ChannelBin14:              15,
		ChannelBin15:              16,
		ChannelBin16:              17,
		ChannelBin17:              18,
		ChannelBin18:              19,
		ChannelBin19:              20,
		ChannelBin20:              21,
		ChannelBin21:              22,
		ChannelBin22:              23,
		ChannelBin23:              24,
	}

	setupClientMock(r, clientM, registersData)

	drv, err := New(1, clientM)
	r.NoError(err)

	out, err := drv.Poll(context.Background())
	r.NoError(err)
	r.Equal(expOut, out)
	r.ElementsMatch(drv.OutputChannels(), lo.Keys(out))

	// invalid data
	registersData = tx8005.Data{
		ProductTXNumber:                 8005,
		SerialNumber:                    "1234567890",
		SensorHumidity:                  863,
		TotalSuspendedParticles:         1500001, // above threshold
		AirXDSupplyVoltage:              11927,
		FanCurrent:                      48,
		SensorTemperature:               3178,
		LaserCurrent:                    75,
		PMSizeA:                         1500001, // above threshold
		PMSizeB:                         1500001, // ...
		PMSizeC:                         1500001, // ...
		PMSizeD:                         1500001, // ...
		PMAverageA1:                     1500001, // ...
		PMAverageB1:                     1500001, // ...
		PMAverageC1:                     1500001, // ...
		PMAverageD1:                     1500001, // ...
		TotalSuspendedParticlesAverage1: 1500001, // ...
		PMAverageA2:                     1500001, // ...
		PMAverageB2:                     1500001, // ...
		PMAverageC2:                     1500001, // ...
		PMAverageD2:                     1500001, // ...
		TotalSuspendedParticlesAverage2: 1500001, // ...
		SampleFlowRate:                  759,
		SamplingPeriod:                  46,
		StatusRegister:                  0,
		Bins: [24]uint16{
			1,
			2,
			3,
			4,
			5,
			6,
			7,
			8,
			9,
			10,
			11,
			12,
			13,
			14,
			15,
			16,
			17,
			18,
			19,
			20,
			21,
			22,
			23,
			24,
		},
	}

	expOut = data.Values{
		ChannelSensorHumidity:     863,
		ChannelAirxdSupplyVoltage: 11.927,
		ChannelFanCurrent:         48,
		ChannelSensorTemperature:  31.78,
		ChannelLaserCurrent:       75,
		ChannelSampleFlowRate:     759,
		ChannelSamplingPeriod:     46,
		ChannelStatusRegister:     0,
		ChannelBin0:               1,
		ChannelBin1:               2,
		ChannelBin2:               3,
		ChannelBin3:               4,
		ChannelBin4:               5,
		ChannelBin5:               6,
		ChannelBin6:               7,
		ChannelBin7:               8,
		ChannelBin8:               9,
		ChannelBin9:               10,
		ChannelBin10:              11,
		ChannelBin11:              12,
		ChannelBin12:              13,
		ChannelBin13:              14,
		ChannelBin14:              15,
		ChannelBin15:              16,
		ChannelBin16:              17,
		ChannelBin17:              18,
		ChannelBin18:              19,
		ChannelBin19:              20,
		ChannelBin20:              21,
		ChannelBin21:              22,
		ChannelBin22:              23,
		ChannelBin23:              24,
	}

	setupClientMock(r, clientM, registersData)

	drv, err = New(1, clientM)
	r.NoError(err)

	out, err = drv.Poll(context.Background())
	r.NoError(err)
	r.Equal(expOut, out)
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
	transactionM.On("Write", []byte{0x1, 0x4, 0x0, 0x0, 0x0, 0x47, 0xb0, 0x38}).Return(nil).Once()
	transactionM.On("Read").
		Run(func(args mock.Arguments) {
			time.Sleep(1200 * time.Millisecond)
		}).
		Return([]byte(nil), nil).Once()

	client := modbus.NewRTUClient(portM)

	drv, err := New(1, client)
	r.NoError(err)

	_, err = drv.Poll(ctx)
	r.EqualError(err, "failed to get data from device: context canceled: context deadline exceeded")
}

func setupClientMock(r *require.Assertions, clientM *modbus.Mock, data tx8005.Data) {
	resp, err := data.MarshalBinary()
	r.NoError(err)

	clientM.On("ReadInputRegisters", uint8(1), uint16(0), uint16(71)).Return(resp, nil).Once()
}
