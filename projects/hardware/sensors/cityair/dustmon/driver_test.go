package dustmon

import (
	"context"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestPoll(t *testing.T) {
	cases := []struct {
		name   string
		input  [][]byte
		mode   string
		expCmd string
		expOut data.Values
		expErr error
	}{
		{
			name: "default mode",
			input: [][]byte{
				[]byte("ID=243C62045C80341 WT=4.129 PmMH=232 "),
				[]byte("PrMH=232 PM2=5 PM9=9 TSPM=9 PmTempOut=0 "),
				[]byte("PR2=5 PR9=8 TSPR=8 PrTempOut=0\n"),
			},
			expCmd: "get\n",
			expOut: data.Values{
				ChannelDeviceUptime:                 4.129,
				ChannelMainSensorUptime:             232,
				ChannelReserveSensorUptime:          232,
				ChannelPM25Primary:                  5,
				ChannelPM10Primary:                  9,
				ChannelPMTotalPrimary:               9,
				ChannelPM25Reserve:                  5,
				ChannelPM10Reserve:                  8,
				ChannelPMTotalReserve:               8,
				ChannelTemperatureErrorFlagsPrimary: 0,
				ChannelTemperatureErrorFlagsReserve: 0,
			},
		},
		{
			name: "extended mode",
			input: [][]byte{
				[]byte("ID=243C620457C80341 WT=4.126 DevT=24.2 T3=27.2 T4=27.1 T0=26.4 "),
				[]byte("T1=26.1 T2=26.1 DevV=11.71 HeaterCur=0.0 PrCur=52 PmCur=50 PmMH"),
				[]byte("=232 PrMH=232 PM1=2 PM2=5 PM9=8 TSPM=8 PmTempOut=0 PR1=3 P"),
				[]byte("R2=5 PR9=7 TSPR=7 PrTempOut=0 check_Fan=1\n"),
			},
			mode:   DataModeExtended,
			expCmd: "getall\n",
			expOut: data.Values{
				ChannelDeviceUptime:                 4.126,
				ChannelMainSensorUptime:             232,
				ChannelReserveSensorUptime:          232,
				ChannelCPUTemperature:               24.2,
				ChannelSensorTemperature0:           26.4,
				ChannelSensorTemperature1:           26.1,
				ChannelSensorTemperature2:           26.1,
				ChannelSensorTemperature3:           27.2,
				ChannelSensorTemperature4:           27.1,
				ChannelVoltage:                      11.71,
				ChannelHeaterCurrent:                0,
				ChannelMainSensorCurrent:            50,
				ChannelReserveSensorCurrent:         52,
				ChannelPM1Primary:                   2,
				ChannelPM25Primary:                  5,
				ChannelPM10Primary:                  8,
				ChannelPMTotalPrimary:               8,
				ChannelPM1Reserve:                   3,
				ChannelPM25Reserve:                  5,
				ChannelPM10Reserve:                  7,
				ChannelPMTotalReserve:               7,
				ChannelTemperatureErrorFlagsPrimary: 0,
				ChannelTemperatureErrorFlagsReserve: 0,
				ChannelHeaterFlags:                  0,
				ChannelFanErrorFlags:                1,
			},
		},
		{
			name:   "incomplete data",
			expCmd: "get\n",
			input: [][]byte{
				[]byte("ID=243C620457C80341 WT=4.126 DevT"),
			},
			expErr: errors.New("scan line: multiple Read calls return no data or error"),
		},
		{
			name:   "invalid fields",
			expCmd: "get\n",
			input: [][]byte{
				[]byte("ID=243C620457C80341 WTf=4.126\n"),
			},
			expErr: errors.New("invalid keys: WTf"),
		},
		{
			name:   "total garbage",
			expCmd: "get\n",
			input: [][]byte{
				[]byte("ADEF#$WT$#GSE%YWTSFDBVWE$#%YGH%adlsjhj034uw ehvb\n"),
			},
			expErr: errors.New("parse data: invalid data"),
		},
		{
			name:   "device not responding",
			input:  [][]byte{},
			expCmd: "get\n",
			expErr: errors.New("no data")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			ctx := context.Background()

			portM := serial.NewMock()
			defer portM.AssertExpectations(t)

			txM := serial.NewTransactionReadWriterMock()
			defer txM.AssertExpectations(t)

			portM.On("Transaction").
				Return(txM).
				Once()

			txM.On("Write", []byte(tc.expCmd)).Return(nil)

			for _, i := range tc.input {
				txM.On("Read").Return(i, nil).Once()
			}

			txM.On("Read").Return([]byte{}, nil)

			drv, err := New(Config{
				Port: portM,
				Mode: tc.mode,
			})
			r.NoError(err)

			res, err := drv.Poll(ctx)
			if tc.expErr == nil {
				r.NoError(err)
				r.Equal(tc.expOut, res)
			} else {
				r.ErrorContains(err, tc.expErr.Error())
			}
		})
	}

	// })
}

func TestOutputChannels(t *testing.T) {
	r := require.New(t)

	drv, err := New(Config{
		Port: serial.NewMock(),
	})
	r.NoError(err)
	r.Equal([]schema.Channel{
		"device_uptime",
		"main_sensor_uptime",
		"reserve_sensor_uptime",
		"voltage",
		"main_sensor_current",
		"reserve_sensor_current",
		"heater_current",
		"pm1_primary",
		"pm1_reserve",
		"pm2.5_primary",
		"pm2.5_reserve",
		"pm10_primary",
		"pm10_reserve",
		"pm_total_primary",
		"pm_total_reserve",
		"sensor_temp0",
		"sensor_temp1",
		"sensor_temp2",
		"sensor_temp3",
		"sensor_temp4",
		"cpu_temp",
		"temp_err_flags_primary",
		"temp_err_flags_reserve",
		"fan_err_flags",
		"heater_flags",
	}, drv.OutputChannels())
}
