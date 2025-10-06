package dust

import (
	"fmt"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/thingenix/dust"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/thingenix/decoders"
)

const (
	lenReadingsResponse = 85
)

// Decoder decoder used to decode raw sensor data from thingenix dust sensor.
type Decoder struct{}

var _ decoders.Decoder = (*Decoder)(nil)

// NewDecoder create a new decoder.
func NewDecoder() *Decoder {
	return &Decoder{}
}

// Decode decodes raw data from sensor into data.Values.
func (dec *Decoder) Decode(raw []byte) (data.Values, error) {
	var d dust.Data

	err := d.UnmarshalBinary(raw)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse incoming data")
	}

	readings := data.Values{
		ChannelStatus:                d.GetNormalizedStatusCode(),
		ChannelBin1MToF:              d.GetNormalizedBin1MToF(),
		ChannelBin3MToF:              d.GetNormalizedBin3MToF(),
		ChannelBin5MToF:              d.GetNormalizedBin5MToF(),
		ChannelBin7MToF:              d.GetNormalizedBin7MToF(),
		ChannelSamplingPeriod:        d.GetNormalizedSamplingPeriod(),
		ChannelSampleFlowRate:        d.GetNormalizedSampleFlowRate(),
		ChannelTemperature:           d.GetNormalizedTemperature(),
		ChannelHumidity:              d.GetNormalizedHumidity(),
		ChannelPM1:                   d.GetNormalizedPM1(),
		ChannelPM25:                  d.GetNormalizedPM25(),
		ChannelPM10:                  d.GetNormalizedPM10(),
		ChannelRejectCountGlitch:     d.GetNormalizedRejectCountGlitch(),
		ChannelRejectCountTOF:        d.GetNormalizedRejectCountTOF(),
		ChannelRejectCountRatio:      d.GetNormalizedRejectCountRatio(),
		ChannelRejectCountOutOfRange: d.GetNormalizedRejectCountOutOfRange(),
		ChannelFanRevCount:           d.GetNormalizedFanRevCount(),
		ChannelLaserStatus:           d.GetNormalizedLaserStatus(),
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
