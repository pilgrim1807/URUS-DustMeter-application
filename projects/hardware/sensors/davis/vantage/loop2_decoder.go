package vantage

import (
	"github.com/pkg/errors"
	"urus.city/projects/hardware/devices/davis/vantage"
)

// Loop2PacketDecoder used to decode data received in LOOP2 format.
// LOOP2 packet is NOT supported in Vantage Pro and only supported in Vantage
// Pro2 (Firmware 1.90 or later) and Vantage Vue.
type Loop2PacketDecoder struct {
}

// NewLoop2PacketDecoder creates new loop2 packet decoder
func NewLoop2PacketDecoder() Decoder {
	return &Loop2PacketDecoder{}
}

// Decode decodes raw data and returns readings map
func (d *Loop2PacketDecoder) Decode(raw []byte) (map[string]float64, error) {
	var data vantage.DataV2
	err := data.UnmarshalBinary(raw)
	if err != nil {
		return nil, errors.Wrap(err, "failed to decode data")
	}

	return map[string]float64{
		ChannelBarometer:              data.GetBarometerNormalized(),
		ChannelInsideTemp:             data.GetInsideTemperatureNormalized(),
		ChannelInsideHumidity:         data.GetInsideHumidityNormalized(),
		ChannelOutsideTemp:            data.GetOutsideTemperatureNormalized(),
		ChannelOutsideHumidity:        data.GetOutsideHumidityNormalized(),
		ChannelWindDirection:          data.GetWindDirectionNormalized(),
		ChannelWindSpeed:              data.GetWindSpeedNormalized(),
		ChannelAvgWindSpeed2min:       data.GetAvgWindSpeed2MinNormalized(),
		ChannelAvgWindSpeed10min:      data.GetAvgWindSpeed10MinNormalized(),
		ChannelWindGust10min:          data.GetWindGust10MinNormalized(),
		ChannelWindGustDirection10min: data.GetWindGustDirection10MinNormalized(),
		ChannelRainRate:               data.GetRainRateNormalized(),
	}, nil
}

// Channels returns supported channels
func (d *Loop2PacketDecoder) Channels() []string {
	return []string{
		ChannelBarometer,
		ChannelInsideTemp,
		ChannelInsideHumidity,
		ChannelOutsideTemp,
		ChannelOutsideHumidity,
		ChannelWindDirection,
		ChannelWindSpeed,
		ChannelAvgWindSpeed2min,
		ChannelAvgWindSpeed10min,
		ChannelWindGust10min,
		ChannelWindGustDirection10min,
		ChannelRainRate,
	}
}
