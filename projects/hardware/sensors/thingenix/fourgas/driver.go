package fourgas

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/devices/filters"
	gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/thingenix"
	"urus.city/projects/hardware/sensors/thingenix/commands"
	"urus.city/projects/hardware/sensors/thingenix/decoders/fourgas"
	"urus.city/projects/hardware/sensors/thingenix/sensors"
)

type driver struct {
	sensor         *thingenix.Sensor
	filter         filters.ValueFilter
	extendedFormat bool
}

// New ...
func New(port serial.Serial, extendedFormat bool) (source.PollableSource, error) {
	sensor := thingenix.New(port)

	// Fixme: Add filters for current and mgm3 channels
	filter, err := filters.NewThresholdFilter(filters.ThresholdFilterConfig{
		fourgas.ChannelTemperature: filters.ThresholdConfig{Min: -70, Max: 70},
		fourgas.ChannelHumidity:    filters.ThresholdConfig{Min: 2, Max: 100},
		fourgas.ChannelPressure:    filters.ThresholdConfig{Min: 90000, Max: 130000},
		fourgas.ChannelGasCO:       filters.ThresholdConfig{Min: 0, Max: 200},
		fourgas.ChannelGasNO2:      filters.ThresholdConfig{Min: 0, Max: 1},
		fourgas.ChannelGasNO:       filters.ThresholdConfig{Min: 0, Max: 1},
		fourgas.ChannelGasSO2:      filters.ThresholdConfig{Min: 0, Max: 2},
		fourgas.ChannelGasH2S:      filters.ThresholdConfig{Min: 0, Max: 10},
		fourgas.ChannelGasNH3:      filters.ThresholdConfig{Min: 0, Max: 50},
		fourgas.ChannelGasHF:       filters.ThresholdConfig{Min: 0, Max: 10},
		fourgas.ChannelGasO3:       filters.ThresholdConfig{Min: 0, Max: 5},
		fourgas.ChannelGasCH2O:     filters.ThresholdConfig{Min: 0, Max: 10},
		fourgas.ChannelGasHCL:      filters.ThresholdConfig{Min: 0, Max: 20},
		fourgas.ChannelGasCL2:      filters.ThresholdConfig{Min: 0, Max: 20},
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to initialize values filter")
	}

	return &driver{
		sensor:         sensor,
		filter:         filter,
		extendedFormat: extendedFormat,
	}, nil
}

// Poll ...
func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	var readings data.Values
	var err error

	ctx, cancel := context.WithTimeout(ctx, 10000*time.Millisecond)
	defer cancel()

	if d.extendedFormat {
		readings, err = commands.GetSensorReadingsExt(ctx, d.sensor)
	} else {
		readings, err = commands.GetSensorReadings(ctx, d.sensor, sensors.FourGas)
	}

	if err != nil {
		return nil, errors.Wrap(err, "failed to get data from sensor")
	}

	good, bad := d.filter.Process(readings)
	if len(bad) > 0 {
		log.
			WithField("data", bad).
			Warn("dropping some data outside of the valid value range")
	}

	return good, nil
}

// OutputChannels ...
func (d *driver) OutputChannels() []schema.Channel {
	channels := []schema.Channel{
		fourgas.ChannelTemperature,
		fourgas.ChannelHumidity,
		fourgas.ChannelPressure,
	}

	for _, gasName := range gt.GasTypeDescription {
		channels = append(
			channels,
			gasName,
		)

		if d.extendedFormat && gasName != gt.GasTypeNoSensor.String() {
			channels = append(
				channels,
				fmt.Sprintf("%s_current", gasName),
			)

			channels = append(
				channels,
				fmt.Sprintf("%s_mgm3", gasName),
			)
		}
	}

	return channels
}
