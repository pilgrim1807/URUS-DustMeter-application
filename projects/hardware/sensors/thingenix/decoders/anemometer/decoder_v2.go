package anemometer

import (
	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/thingenix/anemometer"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/thingenix/decoders"
)

const sensorResponseLengthV2 = 5

// DecoderV2 is a raw data decoder for V2 data format used in newer thingenix sensors.
type DecoderV2 struct {
}

var _ decoders.Decoder = (*DecoderV2)(nil)

// NewDecoderV2 creates new decoder.
func NewDecoderV2() *DecoderV2 {
	return &DecoderV2{}
}

// Decode decodes raw data from sensor into data.Values.
func (d *DecoderV2) Decode(raw []byte) (data.Values, error) {
	var res anemometer.Data

	if len(raw) != sensorResponseLengthV2 {
		return nil, errors.Errorf(
			"invalid data length: expecting %d, got %d bytes",
			sensorResponseLengthV2,
			len(raw),
		)
	}

	// Skip first byte which we do not use anyway and just use the same data decoder as in v1.
	err := res.UnmarshalBinary(raw[1:])
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse incoming data")
	}

	return data.Values{
		ChannelWindSpeed:     res.GetNormalizedWindSpeed(),
		ChannelWindDirection: res.GetNormalizedWindDirection(),
	}, nil
}

// RawResponseLength returns size of the raw device data.
func (d *DecoderV2) RawResponseLength() int {
	return sensorResponseLengthV2
}
