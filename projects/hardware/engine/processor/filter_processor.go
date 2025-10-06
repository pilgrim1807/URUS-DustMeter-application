package processor

import (
	"context"
	"fmt"

	"github.com/antonmedv/expr/vm"
	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

type filterProcessor struct {
	ktx           Context
	exprVM        *vm.VM
	exprEnv       ExprEnv
	predProg      *vm.Program
	inputChannels []schema.Channel
}

var _ Processor = (*filterProcessor)(nil)

func newFilterProcessor(
	ktx Context,
	predProg *vm.Program,
	inputChannels []schema.Channel,
) (Processor, error) {
	return &filterProcessor{
		ktx:           ktx,
		exprVM:        &vm.VM{},
		exprEnv:       ktx.ExprEnvClone(),
		predProg:      predProg,
		inputChannels: inputChannels,
	}, nil
}

// Process implements Processor
func (p *filterProcessor) Process(_ context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	inputVals := d.Values().PickChannels(p.inputChannels)
	if inputVals.Len() != len(p.inputChannels) {
		// not enough data to call the function
		return []*data.ImmutableData{}, nil
	}

	p.exprEnv.SetData(d)
	res, err := p.exprVM.Run(p.predProg, p.exprEnv)
	if err != nil {
		return nil, p.ktx.ContextualizeError(errors.Wrapf(err, "exec predicate expression"))
	}

	resBool, ok := res.(bool)
	if !ok {
		return nil, p.ktx.ContextualizeError(fmt.Errorf("predicate expression exec result is not bool but %T", res))
	}

	if resBool {
		return []*data.ImmutableData{d}, nil
	}

	return []*data.ImmutableData{}, nil
}
