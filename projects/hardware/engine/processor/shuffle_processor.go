package processor

import (
	"context"

	"urus.city/projects/hardware/engine/data"
)

type shuffleProcessor struct {
	rules []ShuffleRule
}

var _ Processor = (*shuffleProcessor)(nil)

func newShuffleProcessor(rules []ShuffleRule) Processor {
	return &shuffleProcessor{
		rules: rules,
	}
}

func (p *shuffleProcessor) Process(ctx context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	vals := data.BuildImmutableValues(func(b *data.ImmutableValuesBuilder) {
		for _, r := range p.rules {
			if val, ok := d.Values().Get(r.Channel); ok {
				outChan := r.Channel
				if r.As != "" {
					outChan = r.As
				}
				b.Set(outChan, val)
			}
		}
	})

	if vals.Len() == 0 {
		return []*data.ImmutableData{}, nil
	}

	return []*data.ImmutableData{
		d.WithValues(vals),
	}, nil
}
