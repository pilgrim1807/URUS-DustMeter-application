package processor

import (
	"context"

	"urus.city/projects/hardware/engine/data"
)

type fanoutProcessor struct {
	ktx   Context
	procs []Processor
}

var _ Processor = (*fanoutProcessor)(nil)

func newFanoutProcessor(ktx Context, procs []Processor) Processor {
	return &fanoutProcessor{
		ktx:   ktx,
		procs: procs,
	}
}

func (pp *fanoutProcessor) Process(ctx context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	if len(pp.procs) == 0 {
		return nil, nil
	}

	resData := []*data.ImmutableData{}

	for _, p := range pp.procs {
		procRes, err := p.Process(ctx, d)
		if err != nil {
			return nil, pp.ktx.ContextualizeError(err)
		}
		resData = append(resData, procRes...)
	}

	return data.MergeByTimestamp(resData), nil
}
