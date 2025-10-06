package deviceproxy

import (
	"context"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

type dpSource struct {
	client      pollClient
	deviceName  string
	outChannels []string
}

var _ source.PollableSource = (*dpSource)(nil)

type pollClient interface {
	PollDevice(context.Context, string) (data.Values, error)
}

func newSource(client pollClient, deviceName string, outChannels []string) *dpSource {
	return &dpSource{
		client:      client,
		deviceName:  deviceName,
		outChannels: outChannels,
	}
}

func (s *dpSource) Poll(ctx context.Context) (data.Values, error) {
	vals, err := s.client.PollDevice(ctx, s.deviceName)
	if err != nil {
		return nil, errors.Wrapf(err, "poll device")
	}

	return vals, nil
}

func (s *dpSource) OutputChannels() []schema.Channel {
	return s.outChannels
}
