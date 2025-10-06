package gank4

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
	"urus.city/projects/hardware/sensors/thingenix/decoders/gank4"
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
	ctx, cancel := context.WithTimeout(ctx, 5000*time.Millisecond)
	defer cancel()

	readings, err := commands.GetSensorReadings(ctx, d.sensor, sensors.Gank4Dust)
	if err != nil {
		return nil, errors.Wrap(err, "get sensor reading")
	}

	return readings, nil
}

// OutputChannels ...
func (d *driver) OutputChannels() []schema.Channel {
	return []schema.Channel{
		gank4.ChannelResultCode,
		gank4.ChannelPM1,
		gank4.ChannelPM25,
		gank4.ChannelPM10,
		gank4.ChannelStatus,
		gank4.ChannelPM1Average,
		gank4.ChannelPM25Average,
		gank4.ChannelPM10Average,
		gank4.ChannelTemperature,
		gank4.ChannelHumidity,
		gank4.ChannelSampleFlowRate,
		gank4.ChannelBin0,
		gank4.ChannelBin1,
		gank4.ChannelBin2,
		gank4.ChannelBin3,
		gank4.ChannelBin4,
		gank4.ChannelBin5,
		gank4.ChannelBin6,
		gank4.ChannelBin7,
		gank4.ChannelBin8,
		gank4.ChannelBin9,
		gank4.ChannelBin10,
		gank4.ChannelBin11,
		gank4.ChannelBin12,
		gank4.ChannelBin13,
		gank4.ChannelBin14,
		gank4.ChannelBin15,
		gank4.ChannelBin16,
		gank4.ChannelBin17,
		gank4.ChannelBin18,
		gank4.ChannelBin19,
		gank4.ChannelBin20,
		gank4.ChannelBin21,
		gank4.ChannelBin22,
		gank4.ChannelBin23,
		gank4.ChannelLaserStatus,
		gank4.ChannelSamplingPeriod,
	}
}
