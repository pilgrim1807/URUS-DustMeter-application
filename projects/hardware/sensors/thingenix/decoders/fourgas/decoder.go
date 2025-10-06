package fourgas

import (
	"fmt"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/thingenix/fourgas"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/thingenix/decoders"
)

const (
	lenReadingsResponse     = 29
	lenReadingsResponseExt  = 61
	lenReadingsResponseExt2 = 61
)

type Data interface {
	GetTemperatureNormalized() float64
	GetHumidityNormalized() float64
	GetAtmPressureNormalized() float64
	GetGasReadings() []fourgas.GasReading

	UnmarshalBinary(data []byte) error
}

// Decoder decoder used to decode raw sensor data from thingenix fourgas sensor.
type Decoder struct{}

var _ decoders.Decoder = (*Decoder)(nil)

// NewDecoder create a new decoder.
func NewDecoder() *Decoder {
	return &Decoder{}
}

// Decode decodes raw data from sensor into data.Values.
func (dec *Decoder) Decode(raw []byte) (data.Values, error) {
	var d fourgas.Data

	err := d.UnmarshalBinary(raw)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse incoming data")
	}

	readings := data.Values{
		ChannelTemperature: d.GetTemperatureNormalized(),
		ChannelHumidity:    d.GetHumidityNormalized(),
		ChannelPressure:    d.GetAtmPressureNormalized(),
	}

	for _, r := range d.GetGasReadings() {
		key := r.GetGasType().String()
		readings[key] = r.GetValueNormalized()
	}

	return readings, nil
}

// RawResponseLength returns size of the raw device response.
func (dec *Decoder) RawResponseLength() int {
	return lenReadingsResponse
}

// DecoderExt decoder used to decode raw data from thingenix fourgas sensor with extended protocol.
type DecoderExt struct{}

// NewDecoderExt creates new decoder.
func NewDecoderExt() *DecoderExt {
	return &DecoderExt{}
}

var _ decoders.Decoder = (*DecoderExt)(nil)

// Decode decodes extended format raw data from sensor into data.Values.
func (dec *DecoderExt) Decode(raw []byte) (data.Values, error) {
	var d fourgas.DataExt

	return decode(raw, &d)
}

// RawResponseLength returns size of the raw device response.
func (dec *DecoderExt) RawResponseLength() int {
	return lenReadingsResponseExt
}

type DecoderExt2 struct{}

// NewDecoderExt2 creates new decoder.
func NewDecoderExt2() *DecoderExt2 {
	return &DecoderExt2{}
}

var _ decoders.Decoder = (*DecoderExt2)(nil)

// Decode decodes extended format v2 data from sensor into data.Values.
func (dec *DecoderExt2) Decode(raw []byte) (data.Values, error) {
	var d fourgas.DataExt2

	return decode(raw, &d)
}

// RawResponseLength returns size of the raw device response.
func (dec *DecoderExt2) RawResponseLength() int {
	return lenReadingsResponseExt2
}

func decode(raw []byte, d Data) (data.Values, error) {
	err := d.UnmarshalBinary(raw)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse incoming data")
	}

	readings := data.Values{
		ChannelTemperature: d.GetTemperatureNormalized(),
		ChannelHumidity:    d.GetHumidityNormalized(),
		ChannelPressure:    d.GetAtmPressureNormalized(),
	}

	for _, r := range d.GetGasReadings() {

		key := r.GetGasType().String()
		readings[key] = r.GetValueNormalized()

		key = fmt.Sprintf("%s_current", r.GetGasType().String())
		readings[key] = r.GetCurrentNormalized()

		key = fmt.Sprintf("%s_mgm3", r.GetGasType().String())
		readings[key] = r.GetValueMgM3Normalized()
	}

	return readings, nil
}
