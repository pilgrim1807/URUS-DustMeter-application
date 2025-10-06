package gpio

import (
	"context"

	"github.com/pkg/errors"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/wirenboard/gpio"
)

const channelName = "value"

type driver struct {
	input    gpio.Input
	inverted bool
}

var _ source.PollableSource = (*driver)(nil)

// New creates new gpio driver instance
func New(input gpio.Input, inverted bool) (source.PollableSource, error) {
	return &driver{
		input:    input,
		inverted: inverted,
	}, nil
}

func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	val, err := d.input.Read()
	if err != nil {
		return nil, errors.Wrap(err, "failed to read gpio input")
	}

	if d.inverted {
		val = !val
	}

	return data.Values{
		channelName: bool2float64(val),
	}, nil
}

func (d *driver) OutputChannels() []schema.Channel {
	return []schema.Channel{channelName}
}

func bool2float64(i bool) float64 {
	if i {
		return 1
	}
	return 0
}
