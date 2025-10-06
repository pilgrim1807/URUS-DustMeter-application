package processor

import (
	"context"
	"fmt"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
)

type combineProcessor struct {
	op CombineOp
}

var _ Processor = (*combineProcessor)(nil)

func newCombineProcessor(op CombineOp) Processor {
	return &combineProcessor{
		op: op,
	}
}

// Process implements Processor
func (p *combineProcessor) Process(_ context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	inputVals := d.Values().PickChannels(p.op.InputChannels())
	if inputVals.Len() != len(p.op.InputChannels()) {
		// not enough data to call the function
		return []*data.ImmutableData{}, nil
	}

	computedVals, err := p.op.Combine(inputVals)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to compute op '%v'", p.op.Name())
	}

	if computedVals.Len() != len(p.op.OutputChannels()) {
		return nil, fmt.Errorf("BUG: op '%v' has a bug in it's process implementations; the numbers of channels and outputs don't match", p.op.Name())
	}

	if computedVals.Len() == 0 {
		return []*data.ImmutableData{}, nil
	}

	return []*data.ImmutableData{
		d.WithValues(computedVals),
	}, nil
}
