package davisws

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDataUnmarshalMarshal(t *testing.T) {
	cases := []struct {
		name string

		in     []byte
		expRes Data
		expErr error
	}{
		{
			name: "real data from sensor",

			in: []byte{
				0x04, 0x03, 0x02, 0x01, // Barometer (Pa)
				0x05, 0x01, // Inside Temperature (C) * 100
				0x06,       // Inside Humidity (RH%)
				0x07, 0x01, // Outside Temperature (C) * 100
				0x08,       // Outside Humidity (RH%)
				0x09, 0x01, // Wind Direction(deg)
				0x01, 0x01, // Wind Speed (m/s) / davis * 10
				0x02, 0x01, // 10 Min Avg Wind Speed (m/s)* 10
				0x03, 0x01, // 2-Min Avg Wind Speed (m/s) * 10
				0x04, 0x01, // 10-Min Wind Gust (m/s) * 10
				0x05, 0x01, // Wind Direction for the 10-Min Wind Gust (deg)
				0x06, 0x01, // Rain Rate (mm/h) * 10
			},
			expRes: Data{
				Pressure:               0x01020304, // Pa
				IndoorTemperatureRaw:   0x0105,     // °C * 100
				IndoorHumidity:         0x06,       // RH%
				TemperatureRaw:         0x0107,     // °C * 100
				Humidity:               0x08,       // RH%
				WindDirection:          0x0109,     // deg
				WindSpeedRaw:           0x0101,     // m/s * 10
				Avg10minWindSpeedRaw:   0x0102,     // m/s * 10
				Avg2minWindSpeedRaw:    0x0103,     // m/s * 10
				Gust10minWindSpeedRaw:  0x0104,     // m/s * 10
				Gust10minWindDirection: 0x0105,     // deg
				RainRateRaw:            0x0106,     // mm/h * 10
			},
		},
		{
			name: "short input",

			in:     []byte{0x11, 0x12, 0x13, 0x14, 0x15},
			expErr: io.ErrUnexpectedEOF,
		},
		{
			name: "empty input",

			in:     []byte{},
			expErr: io.ErrUnexpectedEOF,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := Data{}
			err := res.UnmarshalBinary(tc.in)

			if tc.expErr != nil {
				r.Error(err)
				r.ErrorIs(err, tc.expErr)
				return
			}

			r.NoError(err)
			r.Equal(tc.expRes, res)

			// marshal it back
			resB, err := res.MarshalBinary()
			r.NoError(err)
			r.Equal(tc.in, resB)
		})
	}
}

func TestDataNormalizations(t *testing.T) {
	d := Data{
		IndoorTemperatureRaw:  1234,  // °C * 100
		TemperatureRaw:        -2345, // °C * 100
		WindSpeedRaw:          12,    // m/s * 10
		Avg10minWindSpeedRaw:  23,    // m/s * 10
		Avg2minWindSpeedRaw:   34,    // m/s * 10
		Gust10minWindSpeedRaw: 45,    // m/s * 10
		RainRateRaw:           567,   // mm/h * 10
	}

	r := require.New(t)

	r.Equal(12.34, d.GetIndoorTemperatureNormalized(), "GetIndoorTemperatureNormalized")
	r.Equal(-23.45, d.GetTemperatureNormalized(), "GetTemperatureNormalized")
	r.Equal(1.2, d.GetWindSpeedNormalized(), "GetWindSpeedNormalized")
	r.Equal(2.3, d.GetAvg10minWindSpeedNormalized(), "GetAvg10minWindSpeedNormalized")
	r.Equal(3.4, d.GetAvg2minWindSpeedNormalized(), "GetAvg2minWindSpeedNormalized")
	r.Equal(4.5, d.GetGust10minWindSpeedNormalized(), "GetGust10minWindSpeedNormalized")
	r.Equal(56.7, d.GetRainRateNormalized(), "GetRainRateNormalized")
}
