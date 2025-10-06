package anemometer

import (
	"github.com/pkg/errors"
	"urus.city/projects/hardware/devices/thingenix/anemometer"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/thingenix/decoders"
)

const sensorResponseLength = 4

// Decoder is a raw data decoder for thingenix anemometer sensor.
type Decoder struct {
}

var _ decoders.Decoder = (*Decoder)(nil)

// NewDecoder creates new decoder.
func NewDecoder() *Decoder {
	return &Decoder{}
}

// Decode decodes raw data from sensor into data.Values.
func (d *Decoder) Decode(raw []byte) (data.Values, error) {
	var res anemometer.Data

	err := res.UnmarshalBinary(raw)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse incoming data")
	}

	return data.Values{
		ChannelWindSpeed:     res.GetNormalizedWindSpeed(),
		ChannelWindDirection: res.GetNormalizedWindDirection(),
	}, nil
}

// RawResponseLength returns size of the raw device data.
func (d *Decoder) RawResponseLength() int {
	return sensorResponseLength
}
