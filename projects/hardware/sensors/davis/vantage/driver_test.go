package vantage

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/adapters/serial"
	crc "urus.city/projects/hardware/common/checksums/crc16ccitt"
	ddata "urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/davis/vantage"
	"urus.city/projects/hardware/engine/data"
)

func TestPoll(t *testing.T) {
	type testCase struct {
		name      string
		decoder   Decoder
		command   []byte
		dataCmdFn GetDataCmdFn
		data      ddata.Data
		expRes    data.Values
	}

	tcs := []testCase{
		{
			name:      "Vantage Pro with LOOP packets",
			decoder:   NewLoopPacketDecoder(),
			command:   []byte("LOOP 1\n"),
			dataCmdFn: LoopCommand,
			data: &vantage.Data{
				AvgWindSpeed10Min:  2,     // MPH
				Barometer:          29918, // Hg
				InsideHumidity:     24,
				InsideTemperatue:   728, // F*10
				OutsideHumidity:    25,
				OutsideTemperature: 718, // F*10
				RainRate:           16,  // Clicks
				WindDirection:      346,
				WindSpeed:          1, // MPH
			},
			expRes: data.Values{
				ChannelAvgWindSpeed10min: 0.894,
				ChannelBarometer:         101313.9861020011,
				ChannelInsideHumidity:    24,
				ChannelInsideTemp:        22.666666666666668,
				ChannelOutsideHumidity:   25,
				ChannelOutsideTemp:       22.11111111111111,
				ChannelRainRate:          3.2,
				ChannelWindDirection:     346,
				ChannelWindSpeed:         0.447,
			},
		},
		{
			name:      "Vantage Pro2/Vue with LOOP packets",
			decoder:   NewLoop2PacketDecoder(),
			command:   []byte("LPS 2 1\n"),
			dataCmdFn: LPSCommand,
			data: &vantage.DataV2{
				AvgWindSpeed10Min:      1,
				AvgWindSpeed2Min:       2,
				Barometer:              30575,
				InsideHumidity:         22,
				InsideTemperatue:       725,
				OutsideHumidity:        24,
				OutsideTemperature:     714,
				RainRate:               256,
				WindDirection:          346,
				WindGust10Min:          3,
				WindGustDirection10Min: 360,
				WindSpeed:              1,
			},

			expRes: data.Values{
				ChannelAvgWindSpeed10min:      0.447,
				ChannelAvgWindSpeed2min:       0.894,
				ChannelBarometer:              103538.84367500113,
				ChannelInsideHumidity:         22,
				ChannelInsideTemp:             22.5,
				ChannelOutsideHumidity:        24,
				ChannelOutsideTemp:            21.888888888888893,
				ChannelRainRate:               51.2,
				ChannelWindDirection:          346,
				ChannelWindGust10min:          1.341,
				ChannelWindGustDirection10min: 360,
				ChannelWindSpeed:              0.447,
			},
		},
		{
			name:      "invalid values",
			decoder:   NewLoop2PacketDecoder(),
			command:   []byte("LPS 2 1\n"),
			dataCmdFn: LPSCommand,
			data: &vantage.DataV2{
				Barometer:              14760, // 49983.097 Pa with 5000 min
				InsideTemperatue:       -598,  // -51 *C with -50 min
				OutsideTemperature:     -598,  // ...
				InsideHumidity:         200,   // With 100 max
				OutsideHumidity:        200,   // ...
				WindSpeed:              255,   // 114 m/s with 100 max
				AvgWindSpeed10Min:      255,   // ...
				AvgWindSpeed2Min:       255,   // ...
				WindGust10Min:          255,   // ...
				WindDirection:          380,   // 360 max
				WindGustDirection10Min: 380,   // ...
				RainRate:               50005, // 10001 mm with 10000 max
			},
			expRes: data.Values{},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			ctx := context.Background()

			portM := serial.NewMock()
			defer portM.AssertExpectations(t)

			transactionM := serial.NewTransactionReadWriterMock()
			defer transactionM.AssertExpectations(t)

			resp, err := tc.data.MarshalBinary()
			r.NoError(err)
			resp, err = crc.SignBytesBE(resp)
			r.NoError(err)
			resp = append([]byte{byte(Acknowledge)}, resp...)

			portM.On("Transaction").Return(transactionM, nil).Once()
			transactionM.On("Write", []byte("\n")).Return(nil).Once()
			transactionM.On("Read").Return([]byte("\n\r"), nil).Once()
			transactionM.On("Write", tc.command).Return(nil).Once()
			transactionM.On("Read").Return(resp, nil).Once()

			drv, err := New(portM, tc.decoder, tc.dataCmdFn)
			r.NoError(err)

			readings, err := drv.Poll(ctx)
			r.NoError(err)
			r.Equal(tc.expRes, readings)

			if len(tc.expRes) > 0 {
				r.ElementsMatch(drv.OutputChannels(), lo.Keys(readings))
			}
		})
	}
}

func TestDataTimeout(t *testing.T) {
	r := require.New(t)

	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	transactionM := serial.NewTransactionReadWriterMock()
	defer transactionM.AssertExpectations(t)

	portM.On("Transaction").Return(transactionM, nil).Once()
	transactionM.On("Write", []byte("\n")).Return(nil).Once()
	transactionM.On("Read").Return([]byte("\n\r"), nil).Once()
	transactionM.On("Write", []byte(LoopCommand())).Return(nil).Once()
	transactionM.On("Read").
		Run(func(args mock.Arguments) {
			time.Sleep(1200 * time.Millisecond)
		}).
		Return([]byte(nil), nil).
		Once()

	drv, err := New(portM, NewLoopPacketDecoder(), LoopCommand)
	r.NoError(err)

	_, err = drv.Poll(ctx)
	r.EqualError(err, "failed to read response data: context deadline exceeded")
}
