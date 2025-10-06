package processor

import (
	"context"
	"fmt"

	"github.com/antonmedv/expr/vm"
	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
)

type mapProcessor struct {
	ktx              Context
	exprVM           *vm.VM
	exprEnv          ExprEnv
	compiledBindings []compiledExprBinding
}

var _ Processor = (*mapProcessor)(nil)

func newMapProcessor(ktx Context, compiledBindings []compiledExprBinding) (Processor, error) {
	return &mapProcessor{
		ktx:              ktx,
		compiledBindings: compiledBindings,
		exprVM:           &vm.VM{},
		exprEnv:          ktx.ExprEnvClone(),
	}, nil
}

// Process implements Processor
func (p *mapProcessor) Process(_ context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	b := data.NewImmutableValuesBuilder()

	for _, cb := range p.compiledBindings {
		inputVals := d.Values().PickChannels(cb.InputChannels)
		if inputVals.Len() != len(cb.InputChannels) {
			// not enough data to call the function
			continue
		}

		p.exprEnv.SetData(d)
		res, err := p.exprVM.Run(cb.ExprProg, p.exprEnv)
		if err != nil {
			return nil, p.ktx.ContextualizeError(
				errors.Wrapf(err, "exec expression for output channel '%v'", cb.OutputChannel),
			)
		}

		resf64, ok := res.(float64)
		if !ok {
			return nil, p.ktx.ContextualizeError(
				fmt.Errorf("expression exec result for output channel '%v' is not float64 but %T", cb.OutputChannel, res),
			)
		}

		b.Set(cb.OutputChannel, resf64)
	}

	vals := b.Build()

	if vals.Len() == 0 {
		return []*data.ImmutableData{}, nil
	}

	return []*data.ImmutableData{
		d.WithValues(vals),
	}, nil
}
