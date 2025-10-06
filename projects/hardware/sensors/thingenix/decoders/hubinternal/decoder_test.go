package hubinternal

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/devices/thingenix/hub"
	"urus.city/projects/hardware/engine/data"
)

func TestDecoder(t *testing.T) {
	r := require.New(t)

	sensorData := hub.InternalSensorsData{
		BatteryVoltageRaw:     12345,
		BatteryChargeLevelRaw: 70,
		Flags:                 0b101,
		TemperatureRaw:        3300,
		GXRaw:                 7,
		GYRaw:                 8,
		GZRaw:                 9,
	}

	raw, err := sensorData.MarshalBinary()
	r.NoError(err)
	r.Equal(lenReadingsResponse, len(raw))

	decoder := NewDecoder()
	values, err := decoder.Decode(raw)
	r.NoError(err)

	r.Equal(data.Values{
		"battVoltage": 12.345,
		"battery":     70,
		"extPower":    1,
		"temperature": 33,
		"gX":          0.07,
		"gY":          0.08,
		"gZ":          0.09,
	}, values)
}
