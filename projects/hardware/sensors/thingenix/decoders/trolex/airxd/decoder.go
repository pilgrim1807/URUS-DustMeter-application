package airxd

import (
	"strconv"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/thingenix/adapters/trolex/airxd"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/thingenix/decoders"
)

const (
	lenReadingsResponse = 84
)

// Decoder is used to decode Trolex AirXD data.
type Decoder struct{}

var _ decoders.Decoder = (*Decoder)(nil)

// NewDecoder create a new decoder.
func NewDecoder() *Decoder {
	return &Decoder{}
}

// Decode decodes raw data from sensor into data.Values.
func (dec *Decoder) Decode(raw []byte) (data.Values, error) {
	var d airxd.Data

	err := d.UnmarshalBinary(raw)
	if err != nil {
		return nil, errors.Wrap(err, "parse data")
	}

	readings := data.Values{
		ChannelSamplingPeriod_s:   d.GetSamplingPeriodNormalized(),
		ChannelSampleFlowRate_mls: d.GetSampleFlowRateNormalized(),
		ChannelTemperature:        d.GetTemperatureNormalized(),
		ChannelHumidity:           d.GetHumidityNormalized(),

		ChannelPM1:   d.GetPMASizeNormalized(),
		ChannelPM25:  d.GetPMBSizeNormalized(),
		ChannelPM425: d.GetPMCSizeNormalized(),
		ChannelPM10:  d.GetPMDSizeNormalized(),

		ChannelTSP:             d.GetTotalSuspendedParticulatesNormalized(),
		ChannelSupplyVoltage:   d.GetSupplyVoltageNormalized(),
		ChannelLaserCurrent_mA: d.GetLaserCurrentNormalized(),
		ChannelFanCurrent_mA:   d.GetFanCurrentNormalized(),
		ChannelStatus:          float64(d.Status),
	}

	for i, c := range d.Counts {
		key := "bin" + strconv.Itoa(i)
		readings[key] = float64(c)
	}

	return readings, nil
}

// RawResponseLength returns size of the raw device response.
func (dec *Decoder) RawResponseLength() int {
	return lenReadingsResponse
}
