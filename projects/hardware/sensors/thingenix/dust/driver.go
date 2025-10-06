package dust

import (
	"context"
	"time"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/thingenix"
	"urus.city/projects/hardware/sensors/thingenix/commands"
	"urus.city/projects/hardware/sensors/thingenix/decoders/dust"
	"urus.city/projects/hardware/sensors/thingenix/sensors"
)

type driver struct {
	sensor *thingenix.Sensor
}

// New ...
func New(port serial.Serial) (source.PollableSource, error) {
	sensor := thingenix.New(port)

	return &driver{
		sensor: sensor,
	}, nil
}

// Poll ...
func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	ctx, cancel := context.WithTimeout(ctx, 2000*time.Millisecond)
	defer cancel()

	readings, err := commands.GetSensorReadings(ctx, d.sensor, sensors.Dust)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get data from sensor")
	}

	return readings, nil
}

// OutputChannels ...
func (d *driver) OutputChannels() []schema.Channel {
	channels := []schema.Channel{
		dust.ChannelStatus,
		dust.ChannelBin0,
		dust.ChannelBin1,
		dust.ChannelBin2,
		dust.ChannelBin3,
		dust.ChannelBin4,
		dust.ChannelBin5,
		dust.ChannelBin6,
		dust.ChannelBin7,
		dust.ChannelBin8,
		dust.ChannelBin9,
		dust.ChannelBin10,
		dust.ChannelBin11,
		dust.ChannelBin12,
		dust.ChannelBin13,
		dust.ChannelBin14,
		dust.ChannelBin15,
		dust.ChannelBin16,
		dust.ChannelBin17,
		dust.ChannelBin18,
		dust.ChannelBin19,
		dust.ChannelBin20,
		dust.ChannelBin21,
		dust.ChannelBin22,
		dust.ChannelBin23,
		dust.ChannelBin1MToF,
		dust.ChannelBin3MToF,
		dust.ChannelBin5MToF,
		dust.ChannelBin7MToF,
		dust.ChannelSamplingPeriod,
		dust.ChannelSampleFlowRate,
		dust.ChannelHumidity,
		dust.ChannelPM1,
		dust.ChannelPM25,
		dust.ChannelPM10,
		dust.ChannelRejectCountGlitch,
		dust.ChannelRejectCountTOF,
		dust.ChannelRejectCountRatio,
		dust.ChannelRejectCountOutOfRange,
		dust.ChannelFanRevCount,
		dust.ChannelLaserStatus,
	}

	return channels
}
