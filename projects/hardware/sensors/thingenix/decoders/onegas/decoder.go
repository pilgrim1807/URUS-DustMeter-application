package onegas

import (
	"fmt"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/thingenix/onegas"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/thingenix/decoders"
)

const (
	sensorResponseLength    = 7
	sensorResponseExtLength = 11
)

// Decoder is a raw data decoder for thingenix one gas sensor.
type Decoder struct{}

var _ decoders.Decoder = (*Decoder)(nil)

// NewDecoder creates new decoder.
func NewDecoder() *Decoder {
	return &Decoder{}
}

// Decode decodes raw data from sensor into data.Values.
func (d *Decoder) Decode(raw []byte) (data.Values, error) {
	var res onegas.Data

	err := res.UnmarshalBinary(raw)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse incoming data")
	}

	readings := data.Values{
		ChannelTemperature: res.GetTemperatureNormalized(),
	}

	key := res.GasType.String()
	readings[key] = res.GetGasValueNormalized()

	return readings, nil
}

// RawResponseLength returns size of the raw device data.
func (d *Decoder) RawResponseLength() int {
	return sensorResponseLength
}

// DecoderExt is a raw data decoder for thingenix one gas sensor with extended protocol.
type DecoderExt struct{}

var _ decoders.Decoder = (*DecoderExt)(nil)

// NewDecoderExt creates new decoder.
func NewDecoderExt() *DecoderExt {
	return &DecoderExt{}
}

// Decode decodes raw data from sensor into slice of readings.
func (d *DecoderExt) Decode(raw []byte) (data.Values, error) {
	var res onegas.DataExt

	err := res.UnmarshalBinary(raw)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse incoming data")
	}

	readings := data.Values{
		ChannelTemperature: res.GetTemperatureNormalized(),
	}

	key := res.GasType.String()
	readings[key] = res.GetGasValueNormalized()

	key = fmt.Sprintf("%s_mgm3", res.GasType.String())
	readings[key] = res.GetGasValueNormalizedMgM3()

	return readings, nil
}

// RawResponseLength returns size of the raw device data.
func (d *DecoderExt) RawResponseLength() int {
	return sensorResponseExtLength
}
