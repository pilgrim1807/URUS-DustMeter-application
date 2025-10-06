package hubinternal

import (
	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/thingenix/hub"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/thingenix/decoders"
)

const (
	lenReadingsResponse = 9
)

// Decoder is used to decode internal sensors data from the Thingenix hub.
type Decoder struct{}

var _ decoders.Decoder = (*Decoder)(nil)

// NewDecoder create a new decoder.
func NewDecoder() *Decoder {
	return &Decoder{}
}

// Decode decodes raw data from sensor into data.Values.
func (dec *Decoder) Decode(raw []byte) (data.Values, error) {
	var d hub.InternalSensorsData

	err := d.UnmarshalBinary(raw)
	if err != nil {
		return nil, errors.Wrap(err, "parse data")
	}

	readings := data.Values{
		ChannelBattVoltage: d.GetBatteryVoltageNormalized(),
		ChannelBattery:     d.GetBatteryChargeLevelNormalized(),
		ChannelExtPower:    boolToFloat(d.Flags.HasExternalPower()),
		ChannelTemperature: d.GetTemperatureNormalized(),
		ChannelGX:          d.GetGXNormalized(),
		ChannelGY:          d.GetGYNormalized(),
		ChannelGZ:          d.GetGZNormalized(),
	}

	return readings, nil
}

// RawResponseLength returns size of the raw device response.
func (dec *Decoder) RawResponseLength() int {
	return lenReadingsResponse
}

func boolToFloat(x bool) float64 {
	if x {
		return 1.0
	}
	return 0.0
}
