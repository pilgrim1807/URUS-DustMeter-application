package debug

import (
	"context"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
)

type peekProcessor struct {
	ktx processor.Context
}

var _ processor.Processor = (*peekProcessor)(nil)

func newPeekProcessor(ktx processor.Context) *peekProcessor {
	return &peekProcessor{
		ktx: ktx,
	}
}

func (p *peekProcessor) Process(_ context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	p.ktx.Logger().Warnf(renderPeekingProcessorDataTable(d.ToMutable()))

	return []*data.ImmutableData{d}, nil
}
