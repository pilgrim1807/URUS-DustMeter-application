package processor

import (
	"fmt"
	"strings"

	"github.com/samber/lo"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

type pipelineProvider struct {
	procProvs []Provider
}

var _ Provider = (*pipelineProvider)(nil)

// NewPipelineProvider makes a Pipeline processor provider.
//
// The provided processor is one of the two main flow control processors
// (along with Fanout).
// It composes a list of processor into one processor in a way, which is
// semantically similar to function composition.
// The pipeline input is fed to the first processor's input and the output
// is then fed to the second processor's input and so on. The last processor's
// output is the pipeline's output.
// Before passing the context to children, it modifies it, updating the current hash
// and topology paths.
func NewPipelineProvider(procProvs ...Provider) Provider {
	return &pipelineProvider{
		procProvs: procProvs,
	}
}

// NewProcessor implements Provider
func (pprov *pipelineProvider) NewProcessor(ktx Context) (Processor, []schema.ChannelWithSyncGroups, error) {
	ktx.Logger().Infof("new proc %v%v", strings.Repeat("-", ktx.Depth()), pprov.Name())

	procs := make([]Processor, 0, len(pprov.procProvs))

	inputSchema := ktx.CurrentSchema()

	procHashables := []hashable.Hashable{}
	for i, pprov := range pprov.procProvs {
		i, pprov := i, pprov

		curKtx := ktx.
			AddTopologyPathStep(fmt.Sprintf("%d:%s", i, pprov.Name())).
			WithSchema(inputSchema)

		if len(procHashables) > 0 {
			curKtx = curKtx.AddHashPathStep(hashable.OrderedList(procHashables...))
		}

		procHashables = append(procHashables, pprov.HashableParams())

		var proc Processor
		var err error
		proc, inputSchema, err = pprov.NewProcessor(curKtx)
		if err != nil {
			return nil, nil, ktx.ContextualizeError(err)
		}

		procs = append(procs, proc)
	}

	return newPipelineProcessor(ktx, procs), inputSchema, nil
}

// HashableParams implements Provider
func (pprov *pipelineProvider) HashableParams() hashable.Hashable {
	return hashable.Tagged("Pipeline", hashable.OrderedList(
		lo.Map(pprov.procProvs, func(p Provider, _ int) hashable.Hashable {
			return p.HashableParams()
		})...,
	))
}

// Name implements Provider
func (pprov *pipelineProvider) Name() string {
	return "pipeline"
}
