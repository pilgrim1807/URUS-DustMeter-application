package vantage

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoopDecode(t *testing.T) {
	r := require.New(t)

	data := []byte{
		0x4c, 0x4f, 0x4f, // LOO
		0x14,      // BarTrend
		0x0,       // PacketType
		0x22, 0x4, // NextRecord
		0xde, 0x74, // Barometer
		0xd8, 0x2, // InsideTemperature
		0x18,      // InsideHumidity
		0xce, 0x2, // OutsideTemperature
		0x1,       // WindSpeed
		0x2,       // WindSpeedAvg10Min
		0x5a, 0x1, // WindDirection
		0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, // ExtraTemperatures
		0x20, 0x21, 0x22, 0x23, // SoilTemperatures
		0x30, 0x31, 0x32, 0x33, // LeafTemperatures
		0x19,                                     // OutsideHumidity
		0x40, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, // ExtraHumidities
		0x10, 0x0, // RainRate
		0x05,       // UV
		0x0b, 0x0a, // SolarRadiation
		0x10, 0x20, // StormRain
		0x01, 0x02, // StartDateOfCurrentStorm
		0x03, 0x04, // DayRain
		0xbf, 0x0, // MonthRain
		0x29, 0x1, // YearRain
		0x05, 0x06, // DayET
		0x07, 0x08, // MonthET
		0x09, 0x0a, // YearET
		0x0b, 0x0c, 0x0d, 0x0e, // SoilMoistures
		0x0f, 0x10, 0x11, 0x12, // LeafWetness
		0x13,       // InsideAlarms
		0x14,       // RainAlarms
		0x15, 0x16, // OutsideAlarms
		0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27, // ExtraTempHumAlarms
		0x30, 0x31, 0x32, 0x33, // SoilAndLeafAlarms
		0x28,      // TransmitterBatteryStatus
		0x3c, 0x3, // ConsoleBatteryVoltage
		0x6,       // ForecastIcons
		0x4b,      // ForecastRuleNumber
		0x3a, 0x3, // TimeOfSunrise
		0x4d, 0x6, // TimeOfSunset
	}

	decoder := NewLoopPacketDecoder()
	readings, err := decoder.Decode(data)
	r.NoError(err)
	r.Equal(map[string]float64{
		ChannelAvgWindSpeed10min: 0.894,
		ChannelBarometer:         101313.9861020011,
		ChannelInsideHumidity:    24,
		ChannelInsideTemp:        22.666666666666668,
		ChannelOutsideHumidity:   25,
		ChannelOutsideTemp:       22.11111111111111,
		ChannelRainRate:          3.2,
		ChannelWindDirection:     346,
		ChannelWindSpeed:         0.447,
	}, readings)
}

func TestLoopChannels(t *testing.T) {
	r := require.New(t)

	decoder := NewLoopPacketDecoder()
	channels := decoder.Channels()
	r.ElementsMatch([]string{
		ChannelAvgWindSpeed10min,
		ChannelBarometer,
		ChannelInsideHumidity,
		ChannelInsideTemp,
		ChannelOutsideHumidity,
		ChannelOutsideTemp,
		ChannelRainRate,
		ChannelWindDirection,
		ChannelWindSpeed,
	}, channels)
}
