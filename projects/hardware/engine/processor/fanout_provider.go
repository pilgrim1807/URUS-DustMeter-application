package processor

import (
	"fmt"
	"strings"

	"github.com/samber/lo"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

type fanoutProvider struct {
	procProvs []Provider
}

var _ Provider = (*fanoutProvider)(nil)

// NewFanoutProvider makes a Fanout processor provider.
//
// The provided processor is one of the two main flow control processors
// (along with Pipeline).
// It composes a list of processor into one processor.
// The fanout input is fed to each child processor's input.
// The output of all processors is then combined and returned as the fanout output.
// Before passing the context to children, it modifies it, updating the current
// topology path.
func NewFanoutProvider(procProvs ...Provider) Provider {
	return &fanoutProvider{
		procProvs: procProvs,
	}
}

func (pprov *fanoutProvider) NewProcessor(ktx Context) (Processor, []schema.ChannelWithSyncGroups, error) {
	ktx.Logger().Infof("new proc %v%v", strings.Repeat("-", ktx.Depth()), pprov.Name())

	procs := make([]Processor, 0, len(pprov.procProvs))
	outSchema := []schema.ChannelWithSyncGroups{}

	for i, pprov := range pprov.procProvs {
		curKtx := ktx.
			AddTopologyPathStep(fmt.Sprintf("%d:%s", i, pprov.Name()))

		proc, procOutSchema, err := pprov.NewProcessor(curKtx)
		if err != nil {
			return nil, nil, ktx.ContextualizeError(err)
		}

		procs = append(procs, proc)
		outSchema = append(outSchema, procOutSchema...)
	}

	return newFanoutProcessor(ktx, procs), outSchema, nil
}

func (pprov *fanoutProvider) HashableParams() hashable.Hashable {
	return hashable.Tagged("Fanout", hashable.UnorderedList(
		lo.Map(pprov.procProvs, func(p Provider, _ int) hashable.Hashable {
			return p.HashableParams()
		})...,
	))
}

func (*fanoutProvider) Name() string {
	return "fanout"
}
