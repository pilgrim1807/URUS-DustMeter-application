package processor

import (
	"context"

	"urus.city/projects/hardware/engine/data"
)

type pipelineProcessor struct {
	ktx   Context
	procs []Processor
}

var _ Processor = (*pipelineProcessor)(nil)

func newPipelineProcessor(ktx Context, procs []Processor) Processor {
	return &pipelineProcessor{
		ktx:   ktx,
		procs: procs,
	}
}

func (pp *pipelineProcessor) Process(ctx context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	if len(pp.procs) == 0 {
		return nil, nil
	}

	toProcess := []*data.ImmutableData{d}

	for _, p := range pp.procs {
		nextData := []*data.ImmutableData{}
		for _, pd := range toProcess {
			res, err := p.Process(ctx, pd)
			if err != nil {
				return nil, pp.ktx.ContextualizeError(err)
			}
			nextData = append(nextData, res...)
		}
		toProcess = nextData
	}

	return toProcess, nil
}
