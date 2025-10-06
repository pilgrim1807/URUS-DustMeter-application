package processor

import (
	"context"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
)

type triggerProcessor struct {
	ktx    Context
	params TriggerParams
}

func newTriggerProcessor(ktx Context, params TriggerParams) Processor {
	return &triggerProcessor{
		ktx:    ktx,
		params: params,
	}
}

func (p *triggerProcessor) Process(ctx context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	triggerChannelValuePresent := d.Values().PickChannels(p.params.Channels).Len() > 0

	if !triggerChannelValuePresent {
		return nil, nil
	}

	p.ktx.Logger().Infof("trigger is firing, starting source for %v", p.params.Duration)

	for _, src := range p.params.ControlledSources {
		err := src.RunFor(ctx, p.params.Duration)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to start source")
		}
	}

	return nil, nil
}
