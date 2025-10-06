package processor

import (
	"fmt"
	"strings"

	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

type combineProvider struct {
	op CombineOp
}

var _ Provider = (*combineProvider)(nil)

// CombineOp represents a "combine operation". It is an interface one needs to
// implement when they want, for example, add another arithmetic operation
// (examples are: units conversion, polar to cartesian coordinates conversion, etc).
// Currently there's only one implementor of this interface in the core – CombineBasicOp.
type CombineOp interface {
	Combine(*data.ImmutableValues) (*data.ImmutableValues, error)

	InputChannels() []schema.Channel
	OutputChannels() []schema.Channel
	HashableParams() hashable.Hashable
	Name() string
	Validate() error
}

// NewCombineProvider makes a Combine processor provider.
//
// The provided processor's main function is to combine values from in-sync
// channels. Usually it's just arithmetic operations. The processor checks
// that all needed data is present and, if it is, calls the op's Combine().
// It's designed this way to reduce code duplication when one needs to add
// something as simple as another arithmetic operation.
func NewCombineProvider(op CombineOp) (Provider, error) {
	if err := op.Validate(); err != nil {
		return nil, errors.Wrapf(err, "failed to validate op")
	}

	return &combineProvider{
		op: op,
	}, nil
}

func (pprov *combineProvider) NewProcessor(ktx Context) (Processor, []schema.ChannelWithSyncGroups, error) {
	ktx.Logger().Infof("new proc %v%v", strings.Repeat("-", ktx.Depth()), pprov.Name())

	outSchema, err := pprov.checkSchema(ktx.CurrentSchema())
	if err != nil {
		return nil, nil, ktx.ContextualizeError(err)
	}

	proc := newCombineProcessor(pprov.op)

	return proc, outSchema, nil
}

func (pprov *combineProvider) HashableParams() hashable.Hashable {
	return hashable.Tagged("Combine", hashable.Map{
		"name": hashable.String(pprov.op.Name()),
		"input_channels": hashable.OrderedList(
			lo.Map(pprov.op.InputChannels(), func(ch schema.Channel, _ int) hashable.Hashable {
				return hashable.String(ch)
			})...,
		),
		"output_channels": hashable.OrderedList(
			lo.Map(pprov.op.OutputChannels(), func(ch schema.Channel, _ int) hashable.Hashable {
				return hashable.String(ch)
			})...,
		),
		"params": pprov.op.HashableParams(),
	})
}

func (pprov *combineProvider) Name() string {
	return fmt.Sprintf("combine(%s)", pprov.op.Name())
}

func (pprov *combineProvider) checkSchema(inputSchema []schema.ChannelWithSyncGroups) (outputSchema []schema.ChannelWithSyncGroups, err error) {
	if len(pprov.op.InputChannels()) == 0 {
		return nil, nil
	}

	matchingChans, err := schema.Check(
		inputSchema,
		schema.SameGroup(pprov.op.InputChannels()...),
	)
	if err != nil {
		return nil, err
	}

	for _, ch := range pprov.op.OutputChannels() {
		outputSchema = append(outputSchema, schema.ChannelWithSyncGroups{
			Channel: ch,
			Groups:  schema.CommonGroups(matchingChans),
		})
	}

	return outputSchema, nil
}
