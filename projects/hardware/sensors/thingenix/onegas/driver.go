package onegas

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
	"urus.city/projects/hardware/sensors/thingenix/decoders/onegas"
	"urus.city/projects/hardware/sensors/thingenix/sensors"
)

type driver struct {
	sensor         *thingenix.Sensor
	filter         filters.ValueFilter
	extendedFormat bool
}

// New creates new instance of sensor.
func New(port serial.Serial, extendedFormat bool) (source.PollableSource, error) {
	sensor := thingenix.New(port)

	// FIXME: add filter for mgm3.
	// FIXME: why there is filters for just 3 channels?
	filter, err := filters.NewThresholdFilter(filters.ThresholdFilterConfig{
		onegas.ChannelTemperature: filters.ThresholdConfig{Min: -70, Max: 70},
		onegas.ChannelGasCH4:      filters.ThresholdConfig{Min: 0, Max: 100000},
		onegas.ChannelGasCO2:      filters.ThresholdConfig{Min: 0, Max: 100000},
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

func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	var readings data.Values
	var err error

	ctx, cancel := context.WithTimeout(ctx, 10000*time.Millisecond)
	defer cancel()

	if d.extendedFormat {
		readings, err = commands.GetSensorReadingsExt(ctx, d.sensor)
	} else {
		readings, err = commands.GetSensorReadings(ctx, d.sensor, sensors.OneGas)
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

// OutputChannels returns the list of channels that can be supported by sensor.
// In reality for this particular sensor, driver will give data only
// on temperature channel and one gas channel corresponding to hardware sensor
// attached to device. All other channels won't get any data.
func (d *driver) OutputChannels() []schema.Channel {
	channels := []string{
		onegas.ChannelTemperature,
	}

	for _, gas := range gt.GasTypeDescription {
		channels = append(
			channels,
			gas,
		)

		if d.extendedFormat {
			channels = append(
				channels,
				fmt.Sprintf("%s_mgm3", gas),
			)
		}
	}

	return channels
}
