package gank4

import (
	"fmt"

	"github.com/pkg/errors"
	"urus.city/projects/hardware/devices/thingenix/gank4"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/thingenix/decoders"
)

const (
	lenReadingsResponse = 89
)

// Decoder decoder used to decode raw sensor data from Gank4 dust sensor wrapped in the thingenix protocol.
type Decoder struct{}

var _ decoders.Decoder = (*Decoder)(nil)

// NewDecoder create a new decoder.
func NewDecoder() *Decoder {
	return &Decoder{}
}

// Decode decodes raw data from sensor into data.Values.
func (dec *Decoder) Decode(raw []byte) (data.Values, error) {
	var d gank4.Data

	err := d.UnmarshalBinary(raw)
	if err != nil {
		return nil, errors.Wrap(err, "parse raw data")
	}

	readings := data.Values{
		ChannelResultCode:     d.GetNormalizedResultCode(),
		ChannelPM1:            d.GetNormalizedPM1Total(),
		ChannelPM25:           d.GetNormalizedPM25Total(),
		ChannelPM10:           d.GetNormalizedPM10Total(),
		ChannelStatus:         d.GetNormalizedStatusRegister(),
		ChannelPM1Average:     d.GetNormalizedPM1Average(),
		ChannelPM25Average:    d.GetNormalizedPM25Average(),
		ChannelPM10Average:    d.GetNormalizedPM10Average(),
		ChannelTemperature:    d.GetNormalizedSensorTemperature(),
		ChannelHumidity:       d.GetNormalizedSensorHumidity(),
		ChannelSampleFlowRate: d.GetNormalizedSampleFlowRate(),
		ChannelLaserStatus:    d.GetNormalizedLaserStatus(),
		ChannelSamplingPeriod: d.GetNormalizedSamplingPeriod(),
	}
	for i, r := range d.GetNormalizedBins() {
		key := fmt.Sprintf("bin%d", i)
		readings[key] = r
	}

	return readings, nil
}

// RawResponseLength returns size of the raw device response.
func (dec *Decoder) RawResponseLength() int {
	return lenReadingsResponse
}
