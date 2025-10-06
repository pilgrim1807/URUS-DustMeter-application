package anemometer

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
	"urus.city/projects/hardware/sensors/thingenix/decoders"
	"urus.city/projects/hardware/sensors/thingenix/decoders/anemometer"
)

type driver struct {
	sensor  *thingenix.Sensor
	decoder decoders.Decoder
}

// New ...
func New(port serial.Serial, decoderVersion int) (source.PollableSource, error) {
	var decoder decoders.Decoder

	switch decoderVersion {
	case 0, 1:
		decoder = anemometer.NewDecoder()
	case 2:
		decoder = anemometer.NewDecoderV2()
	default:
		return nil, errors.Errorf("invalid decoder version %d", decoderVersion)
	}

	return &driver{
		sensor:  thingenix.New(port),
		decoder: decoder,
	}, nil
}

// Poll ...
func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	var readings data.Values
	var err error

	ctx, cancel := context.WithTimeout(ctx, 30000*time.Millisecond)
	defer cancel()

	raw, err := commands.GetSensorReadingsRaw(ctx, d.sensor, d.decoder.RawResponseLength())
	if err != nil {
		return nil, errors.Wrap(err, "failed to get data from sensor")
	}

	readings, err = d.decoder.Decode(raw)
	if err != nil {
		return nil, errors.Wrap(err, "failed to decode readings data")
	}

	return readings, nil
}

// OutputChannels ...
func (d *driver) OutputChannels() []schema.Channel {
	channels := []schema.Channel{
		anemometer.ChannelWindSpeed,
		anemometer.ChannelWindDirection,
	}

	return channels
}
