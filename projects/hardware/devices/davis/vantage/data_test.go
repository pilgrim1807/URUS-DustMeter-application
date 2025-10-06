package vantage

import (
	"io"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestDataMarshalUnmarshal(t *testing.T) {
	type testCase struct {
		name   string
		in     []byte
		expOut Data
		expErr error
	}

	tcs := []testCase{
		{
			name: "valid data",
			in: []byte{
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
				0x0a, 0x0d, // \n\r
			},
			expOut: Data{
				BarTrend:                 20,
				NextRecord:               0x422,
				Barometer:                29918,
				InsideTemperatue:         728,
				InsideHumidity:           24,
				OutsideTemperature:       718,
				WindSpeed:                1,
				AvgWindSpeed10Min:        2,
				WindDirection:            346,
				ExtraTemperatures:        [7]uint8{16, 17, 18, 19, 20, 21, 22},
				SoilTemperatures:         [4]uint8{32, 33, 34, 35},
				LeafTemperatures:         [4]uint8{48, 49, 50, 51},
				OutsideHumidity:          25,
				ExtraHumidities:          [7]uint8{64, 65, 66, 67, 68, 69, 70},
				RainRate:                 16,
				UV:                       5,
				SolarRadiation:           2571,
				StormRain:                8208,
				StartDateOfCurrentStorm:  513,
				DayRain:                  1027,
				MonthRain:                191,
				YearRain:                 297,
				DayET:                    1541,
				MonthET:                  2055,
				YearET:                   2569,
				SoilMoistures:            [4]uint8{11, 12, 13, 14},
				LeafWetness:              [4]uint8{15, 16, 17, 18},
				InsideAlarms:             19,
				RainAlarms:               20,
				OutsideAlarms:            5653,
				ExtraTempHumidityAlarms:  [8]uint8{32, 33, 34, 35, 36, 37, 38, 39},
				SoilAndLeafAlarms:        [4]uint8{48, 49, 50, 51},
				TransmitterBatteryStatus: 40,
				ConsoleBatteryVoltage:    828,
				ForecastIcons:            6,
				ForecastRuleNumber:       75,
				TimeOfSunrise:            826,
				TimeOfSunset:             1613,
			},
		},
		{
			name: "v2 data",
			in: []byte{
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
				0xff,       // Unused
				0x1,        // Unused
				0x13,       // Next10MinWindSpeedGraphPointer
				0x14,       // Next15MinWindSpeedGraphPointer
				0x16,       // NextHourlyWindSpeedGraphPointer
				0xa,        // NextDailyWindSpeedGraphPointer
				0xb,        // NextMinuteRainGraphPointer
				0x8,        // NextRainstormGraphPointer
				0xb,        // RainMinute
				0x2,        // NextMonthlyRain
				0x3,        // NextYearlyRain
				0x4,        // NextSeasonalRain
				0xff, 0x7f, // Unused
				0xff, 0x7f, // Unused
				0xff, 0x7f, // Unused
				0xff, 0x7f, // Unused
				0xff, 0x7f, // Unused
				0xff, 0x7f, // Unused
				0xa, 0xd, // \n\r
				0xa7, 0x96, // CRC
			},
			expErr: errors.New("invalid packet type: 0x1"),
		},
		{
			name:   "invalid magic",
			in:     []byte("WHATEVER"),
			expErr: errors.New("invalid magic"),
		},
		{
			name: "truncated data",
			in: []byte{
				0x4c, 0x4f, 0x4f, 0x14, 0x0, 0x22, 0x4, 0xde, 0x74,
			},
			expErr: io.ErrUnexpectedEOF,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			var data Data

			r := require.New(t)

			err := data.UnmarshalBinary(tc.in)
			if tc.expErr != nil {
				r.ErrorContains(err, tc.expErr.Error())
				return
			}
			r.NoError(err)
			r.Equal(tc.expOut, data)

			res, err := data.MarshalBinary()
			r.NoError(err)
			r.Equal(tc.in, res)
		})
	}

}

func TestDataNormalization(t *testing.T) {
	r := require.New(t)

	data := Data{
		Barometer:          29918,
		InsideTemperatue:   770,
		InsideHumidity:     35,
		OutsideTemperature: 788,
		OutsideHumidity:    45,
		WindDirection:      180,
		WindSpeed:          1,
		AvgWindSpeed10Min:  2,
		RainRate:           4,
	}

	r.Equal(101313.9861020011, data.GetBarometerNormalized())
	r.Equal(25.0, data.GetInsideTemperatureNormalized())
	r.Equal(35.0, data.GetInsideHumidityNormalized())
	r.Equal(26.0, data.GetOutsideTemperatureNormalized())
	r.Equal(45.0, data.GetOutsideHumidityNormalized())
	r.Equal(180.0, data.GetWindDirectionNormalized())
	r.Equal(0.447, data.GetWindSpeedNormalized())
	r.Equal(0.894, data.GetAvgWindSpeed10MinNormalized())
	r.Equal(0.8, data.GetRainRateNormalized())
}
