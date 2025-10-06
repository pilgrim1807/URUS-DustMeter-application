package anemometer

import (
	"testing"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/devices/thingenix/anemometer"
	"urus.city/projects/hardware/engine/data"
)

func TestDecoder(t *testing.T) {
	r := require.New(t)

	sensorData := anemometer.Data{
		WindSpeed:     1000,
		WindDirection: 180,
	}

	raw, err := sensorData.MarshalBinary()
	r.NoError(err)
	r.Equal(sensorResponseLength, len(raw))

	decoder := NewDecoder()
	values, err := decoder.Decode(raw)
	r.NoError(err)

	r.Equal(data.Values{
		"wind_speed":     10,
		"wind_direction": 180,
	}, values)
	r.Equal(decoder.RawResponseLength(), sensorResponseLength)
}
