package ws

import (
	"github.com/pkg/errors"

	davisws "urus.city/projects/hardware/devices/thingenix/adapters/davis/ws"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/thingenix/decoders"
)

const (
	lenReadingsResponse = 24
)

// Decoder is used to decode Davis WS data.
type Decoder struct{}

var _ decoders.Decoder = (*Decoder)(nil)

// NewDecoder create a new decoder.
func NewDecoder() *Decoder {
	return &Decoder{}
}

// Decode decodes raw data from sensor into data.Values.
func (dec *Decoder) Decode(raw []byte) (data.Values, error) {
	var d davisws.Data

	err := d.UnmarshalBinary(raw)
	if err != nil {
		return nil, errors.Wrap(err, "parse data")
	}

	readings := data.Values{
		ChannelPressure_Pa:             float64(d.Pressure),
		ChannelIndoorTemperature:       d.GetIndoorTemperatureNormalized(),
		ChannelIndoorHumidity:          float64(d.IndoorHumidity),
		ChannelTemperature:             d.GetTemperatureNormalized(),
		ChannelHumidity:                float64(d.Humidity),
		ChannelWindDirection:           float64(d.WindDirection),
		ChannelWindSpeed:               d.GetWindSpeedNormalized(),
		ChannelAvg10min_windSpeed:      d.GetAvg10minWindSpeedNormalized(),
		ChannelAvg2min_windSpeed:       d.GetAvg2minWindSpeedNormalized(),
		ChannelGust10min_windSpeed:     d.GetGust10minWindSpeedNormalized(),
		ChannelGust10min_windDirection: float64(d.Gust10minWindDirection),
		ChannelRainRate_mmh:            d.GetRainRateNormalized(),
	}

	return readings, nil
}

// RawResponseLength returns size of the raw device response.
func (dec *Decoder) RawResponseLength() int {
	return lenReadingsResponse
}
