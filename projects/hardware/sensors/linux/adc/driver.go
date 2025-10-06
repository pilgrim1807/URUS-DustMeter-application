package adc

import (
	"context"

	"github.com/pkg/errors"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

type adcSensor struct {
	input *Input
}

var _ source.PollableSource = (*adcSensor)(nil)

// NewADCSensor ...
func NewADCSensor(name string, channel int) (source.PollableSource, error) {
	input, err := New(name, channel)
	if err != nil {
		return nil, errors.Wrap(err, "create input")
	}

	return newWithInput(input)
}

func newWithInput(input *Input) (source.PollableSource, error) {
	return &adcSensor{
		input: input,
	}, nil
}

func (s *adcSensor) Poll(ctx context.Context) (data.Values, error) {
	val, err := s.input.Value()
	if err != nil {
		return nil, errors.Wrap(err, "read value")
	}

	return data.Values{
		ChannelValue: val,
	}, nil
}

func (s *adcSensor) OutputChannels() []schema.Channel {
	return []schema.Channel{
		ChannelValue,
	}
}
