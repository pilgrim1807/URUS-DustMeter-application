package processor

import (
	"fmt"
	"strings"

	"github.com/antonmedv/expr"
	"github.com/antonmedv/expr/vm"
	"github.com/pkg/errors"
	"github.com/samber/lo"

	g "urus.city/projects/hardware/common/go/generics"
	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

type mapProvider struct {
	exprBindings []ExprBinding
}

// ExprBinding is a binding of a mapping expression to an output channel name.
type ExprBinding struct {
	// OutputChannel is the name of an output channel.
	OutputChannel schema.Channel
	// ExprString is the expression to compute the given output channel.
	// The execution environment contains the conventinal `time` and `ch`
	// fields (see `ExprEnv`).
	ExprString string
}

type compiledExprBinding struct {
	OutputChannel schema.Channel
	ExprProg      *vm.Program
	InputChannels []schema.Channel
}

// NewMapProvider makes a Map processor provider.
//
// The provided processor computes a list of output channels by applying
// user-provided expressions to its input. There's one expression per output
// channel, so the expressions are scalar float64-valued expression.
func NewMapProvider(exprBindings []ExprBinding) (Provider, error) {
	if len(exprBindings) == 0 {
		return nil, fmt.Errorf("must provide at least one expression binding")
	}

	return &mapProvider{
		exprBindings: exprBindings,
	}, nil
}

// NewProcessor implements Provider.
func (pprov *mapProvider) NewProcessor(ktx Context) (Processor, []schema.ChannelWithSyncGroups, error) {
	ktx.Logger().Infof("new proc %v%v", strings.Repeat("-", ktx.Depth()), pprov.Name())

	compiledBindings, err := pprov.compileBindings(ktx.ExprEnvClone())
	if err != nil {
		return nil, nil, ktx.ContextualizeError(err)
	}

	outSchema, err := pprov.checkSchema(ktx.CurrentSchema(), compiledBindings)
	if err != nil {
		return nil, nil, ktx.ContextualizeError(err)
	}

	proc, err := newMapProcessor(ktx, compiledBindings)
	if err != nil {
		return nil, nil, ktx.ContextualizeError(err)
	}

	return proc, outSchema, nil
}

// HashableParams implements Provider.
func (pprov *mapProvider) HashableParams() hashable.Hashable {
	return hashable.Tagged("MapProc", hashable.Map{
		"exprs": hashable.UnorderedList(
			lo.Map(pprov.exprBindings, func(eb ExprBinding, _ int) hashable.Hashable {
				return hashable.Map{
					"out":  hashable.String(eb.OutputChannel),
					"expr": hashable.String(strings.TrimSpace(eb.ExprString)),
				}
			})...),
	})
}

// Name implements Provider.
func (pprov *mapProvider) Name() string {
	return "map"
}

func (pprov *mapProvider) compileBindings(env ExprEnv) ([]compiledExprBinding, error) {
	return g.MapWithError(
		pprov.exprBindings,
		func(eb ExprBinding, _ int) (compiledExprBinding, error) {
			prog, chanRefs, err := CompileExpr(eb.ExprString, env, expr.AsFloat64())
			if err != nil {
				return compiledExprBinding{},
					errors.Wrapf(err, "compile expr for output channel '%v'", eb.OutputChannel)
			}

			return compiledExprBinding{
				ExprProg:      prog,
				InputChannels: chanRefs,
				OutputChannel: eb.OutputChannel,
			}, nil
		})
}

func (pprov *mapProvider) checkSchema(
	inputSchema []schema.ChannelWithSyncGroups,
	compiledBindings []compiledExprBinding,
) (outputSchema []schema.ChannelWithSyncGroups, err error) {
	return g.MapWithError(
		compiledBindings,
		func(cb compiledExprBinding, _ int) (schema.ChannelWithSyncGroups, error) {
			if len(cb.InputChannels) > 0 {
				matchingChans, err := schema.Check(
					inputSchema,
					schema.SameGroup(cb.InputChannels...),
				)
				if err != nil {
					return schema.ChannelWithSyncGroups{},
						errors.Wrapf(err, "check schema for output channel '%v'", cb.OutputChannel)
				}

				return schema.ChannelWithSyncGroups{
					Channel: cb.OutputChannel,
					Groups:  schema.CommonGroups(matchingChans),
				}, nil
			}

			return schema.ChannelWithSyncGroups{
				Channel: cb.OutputChannel,
				Groups:  schema.UniqueGroups(inputSchema),
			}, nil
		})
}
