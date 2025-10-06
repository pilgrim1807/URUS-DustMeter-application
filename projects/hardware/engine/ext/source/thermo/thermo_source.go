package thermo

import (
	"context"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

type thermoSource struct {
	client Client
}

var _ source.PollableSource = (*thermoSource)(nil)

// New creates new source for thermo service client.
func New(client Client) (source.PollableSource, error) {
	return &thermoSource{
		client: client,
	}, nil
}

func (s *thermoSource) OutputChannels() []schema.Channel {
	return []schema.Channel{
		ChannelHeater,
	}
}

func (s *thermoSource) Poll(ctx context.Context) (data.Values, error) {
	enabled, err := s.client.IsHeaterEnabled(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "get heater state")
	}

	return data.Values{
		ChannelHeater: boolToFloat64(enabled),
	}, nil
}

func boolToFloat64(val bool) float64 {
	if val {
		return 1
	}
	return 0
}
