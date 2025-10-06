package vantage

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoop2Decode(t *testing.T) {
	r := require.New(t)

	data := []byte{
		0x4c, 0x4f, 0x4f, // LOO
		0x14,       // BarTrend
		0x1,        // PacketType
		0xff, 0x7f, // Unused
		0x6f, 0x77, // Barometer
		0xd5, 0x2, //InsideTemperature
		0x16,      // InsideHumidity
		0xca, 0x2, // OutsideTemperature
		0x1,       // WindSpeed
		0xff,      // Unused
		0x5a, 0x1, // WindDirection
		0x0, 0x1, // 1AvgWindSpeed10Min
		0x0, 0x2, // AvgWindSpeed2Min
		0x0, 0x3, // WindGust10Min
		0x68, 0x1, // WinGustdDirection10Min
		0xff, 0x7f, 0xff, 0x7f, // Unused
		0x21, 0x0, // DewPoint
		0xff,      // Unused
		0x18,      // OutsideHumidity
		0xff,      // Unused
		0x44, 0x0, // HeatIndex
		0x47, 0x0, // WindChill
		0xff, 0x0, // THSWIndex
		0x0, 0x1, // RainRate
		0xff,       // UV
		0xff, 0x7f, // SolarRadiation
		0x0, 0x1, // StormRain
		0xff, 0xff, // StartDateOfCurrentStorm
		0x1, 0x0, // DailyRain
		0x2, 0x0, // Last15MinRain
		0x3, 0x0, // LastHourRain
		0x4, 0x0, // DailyET
		0x5, 0x0, // Last24HourRain
		0x2,       // BarometricReductionMethod
		0x0, 0x10, // BarometricOffset
		0xf0, 0xff, // BarometricCalibrationNumber
		0x74, 0x75, // BarometrictSensorRawReading
		0x75, 0x75, // AbsBarometrictPressure
		0x7c, 0x77, // AltimeterSetting
		0xff, // Unused
		0x1,  // Unused
		0x13, // Next10MinWindSpeedGraphPointer
		0x14, // Next15MinWindSpeedGraphPointer
		0x16, // NextHourlyWindSpeedGraphPointer
		0xa,  // NextDailyWindSpeedGraphPointer
		0xb,  // NextMinuteRainGraphPointer
		0x8,  // NextRainstormGraphPointer
		0xb,  // RainMinute
		0x2,  // NextMonthlyRain
		0x3,  // NextYearlyRain
		0x4,  // NextSeasonalRain
	}

	decoder := NewLoop2PacketDecoder()
	readings, err := decoder.Decode(data)
	r.NoError(err)
	r.Equal(map[string]float64{
		ChannelAvgWindSpeed10min:      114.432,
		ChannelAvgWindSpeed2min:       228.864,
		ChannelBarometer:              103538.84367500113,
		ChannelInsideHumidity:         22,
		ChannelInsideTemp:             22.5,
		ChannelOutsideHumidity:        24,
		ChannelOutsideTemp:            21.888888888888893,
		ChannelRainRate:               51.2,
		ChannelWindDirection:          346,
		ChannelWindGust10min:          343.296,
		ChannelWindGustDirection10min: 360,
		ChannelWindSpeed:              0.447,
	}, readings)
}

func TestLoop2Channels(t *testing.T) {
	r := require.New(t)

	decoder := NewLoop2PacketDecoder()
	channels := decoder.Channels()
	r.ElementsMatch([]string{
		ChannelAvgWindSpeed10min,
		ChannelAvgWindSpeed2min,
		ChannelBarometer,
		ChannelInsideHumidity,
		ChannelInsideTemp,
		ChannelOutsideHumidity,
		ChannelOutsideTemp,
		ChannelRainRate,
		ChannelWindDirection,
		ChannelWindGust10min,
		ChannelWindGustDirection10min,
		ChannelWindSpeed,
	}, channels)
}
