package vantage

import (
	"github.com/pkg/errors"
	"urus.city/projects/hardware/devices/davis/vantage"
)

// LoopPacketDecoder used to decode data received from LOOP commnad.
// LOOP packet supported by all Vantage weather stations
type LoopPacketDecoder struct {
}

// NewLoopPacketDecoder creates a new loop packet decoder
func NewLoopPacketDecoder() Decoder {
	return &LoopPacketDecoder{}
}

// Decode decodes raw data and returns readings map
func (d *LoopPacketDecoder) Decode(raw []byte) (map[string]float64, error) {
	var data vantage.Data
	err := data.UnmarshalBinary(raw)
	if err != nil {
		return nil, errors.Wrap(err, "failed to decode data")
	}

	return map[string]float64{
		ChannelBarometer:         data.GetBarometerNormalized(),
		ChannelInsideTemp:        data.GetInsideTemperatureNormalized(),
		ChannelInsideHumidity:    data.GetInsideHumidityNormalized(),
		ChannelOutsideTemp:       data.GetOutsideTemperatureNormalized(),
		ChannelOutsideHumidity:   data.GetOutsideHumidityNormalized(),
		ChannelWindDirection:     data.GetWindDirectionNormalized(),
		ChannelWindSpeed:         data.GetWindSpeedNormalized(),
		ChannelAvgWindSpeed10min: data.GetAvgWindSpeed10MinNormalized(),
		ChannelRainRate:          data.GetRainRateNormalized(),
	}, nil
}

// Channels returns supported channels
func (d *LoopPacketDecoder) Channels() []string {
	return []string{
		ChannelBarometer,
		ChannelInsideTemp,
		ChannelInsideHumidity,
		ChannelOutsideTemp,
		ChannelOutsideHumidity,
		ChannelWindDirection,
		ChannelWindSpeed,
		ChannelAvgWindSpeed10min,
		ChannelRainRate,
	}
}
