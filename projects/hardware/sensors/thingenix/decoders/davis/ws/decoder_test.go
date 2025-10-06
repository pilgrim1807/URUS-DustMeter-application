package ws

import (
	"testing"

	"github.com/stretchr/testify/require"

	davisws "urus.city/projects/hardware/devices/thingenix/adapters/davis/ws"
	"urus.city/projects/hardware/engine/data"
)

func TestDecoder(t *testing.T) {
	r := require.New(t)

	sensorData := davisws.Data{
		Pressure:               10100,
		IndoorTemperatureRaw:   1500,
		IndoorHumidity:         34,
		TemperatureRaw:         2300,
		Humidity:               59,
		WindDirection:          180,
		WindSpeedRaw:           300,
		Avg10minWindSpeedRaw:   250,
		Avg2minWindSpeedRaw:    280,
		Gust10minWindSpeedRaw:  500,
		Gust10minWindDirection: 270,
		RainRateRaw:            110,
	}

	raw, err := sensorData.MarshalBinary()
	r.NoError(err)
	r.Equal(lenReadingsResponse, len(raw))

	decoder := NewDecoder()
	values, err := decoder.Decode(raw)
	r.NoError(err)

	r.Equal(data.Values{
		"pressure_Pa":             10100,
		"indoorTemperature":       15,
		"indoorHumidity":          34,
		"temperature":             23,
		"humidity":                59,
		"windDirection":           180,
		"windSpeed":               30,
		"avg10min_windSpeed":      25,
		"avg2min_windSpeed":       28,
		"gust10min_windSpeed":     50,
		"gust10min_windDirection": 270,
		"rainRate_mmh":            11,
	}, values)
}
