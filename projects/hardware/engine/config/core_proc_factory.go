package config

import (
	"fmt"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/samber/lo"
	"gopkg.in/yaml.v3"

	th "urus.city/projects/hardware/common/go/types/time_helpers"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/processor"
)

type coreProcFactory struct {
	cfact.Factory[parsed.Unit, processor.Provider]

	tzOffset            time.Duration
	aggrProviderFactory cfact.Factory[parsed.Unit, processor.AggregateProvider]
	procCreator         coreProcCreator
}

var _ cfact.Factory[parsed.Unit, processor.Provider] = (*coreProcFactory)(nil)

type coreProcCreator interface {
	NewPipeline(...processor.Provider) processor.Provider
	NewFanout(...processor.Provider) processor.Provider
	NewWindow(th.Window, processor.AggregateProvider) processor.Provider
	NewShuffle(...processor.ShuffleRule) processor.Provider
	NewMap([]processor.ExprBinding) (processor.Provider, error)
	NewFilter(string) (processor.Provider, error)
}

func newCoreProcFactory(
	innerProcProviderFact cfact.Factory[parsed.Unit, processor.Provider],
	aggrProviderFactory cfact.Factory[parsed.Unit, processor.AggregateProvider],
	tzOffset time.Duration,
) *coreProcFactory {
	return newCoreProcFactoryWithProcCreator(
		innerProcProviderFact,
		aggrProviderFactory,
		tzOffset,
		&procCreatorImpl{},
	)
}

func newCoreProcFactoryWithProcCreator(
	innerProcProviderFact cfact.Factory[parsed.Unit, processor.Provider],
	aggrProviderFactory cfact.Factory[parsed.Unit, processor.AggregateProvider],
	tzOffset time.Duration,
	procCreator coreProcCreator,
) *coreProcFactory {
	pf := &coreProcFactory{
		tzOffset:            tzOffset,
		aggrProviderFactory: aggrProviderFactory,
		procCreator:         procCreator,
	}

	pf.Factory = cfact.TryInOrder(
		pf.ownFactory(),
		innerProcProviderFact,
	)

	return pf
}

func (pf *coreProcFactory) ownFactory() cfact.Factory[parsed.Unit, processor.Provider] {
	return cfact.MapFactory[parsed.Unit, processor.Provider]{
		"pipeline": cfact.MapParams(pf.makePipeline),
		"fanout":   cfact.MapParams(pf.makeFanout),
		"window":   cfact.MapParams(pf.makeWindow),
		"shuffle":  cfact.MapParams(pf.makeShuffle),
		"map":      cfact.MapParams(pf.makeMap),
		"filter":   cfact.MapParams(pf.makeFilter),

		// NB: combine is not exposed because it still has unstable API
	}
}

// ProcessorConfig is the root cofig node of any processor.
type ProcessorConfig struct {
	// Enum. One of the processor kinds known in the context. Used by processor factories.
	// Required.
	Kind string `yaml:"kind" json:"kind"`
	// Passed to processor factories along with Kind.
	Options yaml.Node `yaml:"options" json:"options"`
}

// Validate ...
func (c ProcessorConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Kind, validation.Required),
	)
}

// PipelineConfig is the config for the Pipeline processor.
type PipelineConfig struct {
	// A list of child processor configs.
	// Required.
	Children []WYN[ProcessorConfig] `yaml:"children" json:"children"`
}

// Validate ...
func (c PipelineConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Children, validation.Required),
	)
}

func (pf *coreProcFactory) makePipeline(options PipelineConfig) parsed.Value[parsed.Unit, processor.Provider] {
	return pf.procList(options.Children, pf.procCreator.NewPipeline)
}

// FanoutConfig is the config for the Fanout processor.
type FanoutConfig struct {
	// A list of child processor configs.
	// Required.
	Children []WYN[ProcessorConfig] `yaml:"children" json:"children"`
}

// Validate ...
func (c FanoutConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Children, validation.Required),
	)
}

func (pf *coreProcFactory) makeFanout(options FanoutConfig) parsed.Value[parsed.Unit, processor.Provider] {
	return pf.procList(options.Children, pf.procCreator.NewFanout)
}

// WindowConfig is the config for the Window processor.
type WindowConfig struct {
	// Window size.
	// Required. Must be > 0.
	Size time.Duration `yaml:"size" json:"size"`
	// Enum. One of the aggregate kinds known in the context. Used by aggregate factories.
	// Required.
	AggregateKind string `yaml:"aggregate_kind" json:"aggregate_kind"`
	// Passed to aggregate factories along with Kind.
	AggregateOptions yaml.Node `yaml:"aggregate_options" json:"aggregate_options"`
}

// Validate ...
func (c WindowConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.AggregateKind, validation.Required),
		validation.Field(&c.Size, validation.Required, validation.Min(0).Exclusive()),
	)
}

func (pf *coreProcFactory) makeWindow(options WindowConfig) parsed.Value[parsed.Unit, processor.Provider] {
	pap := pf.aggrProviderFactory.
		Make(options.AggregateKind, options.AggregateOptions).
		MapErrs(AddErrorContextFromNode("aggregate", options.AggregateOptions))

	return parsed.Map(
		pap,
		func(ap processor.AggregateProvider) (processor.Provider, error) {
			prov := pf.procCreator.NewWindow(
				pf.windowWithTZOffset(options.Size),
				ap,
			)

			return prov, nil
		},
	)
}

// ShuffleConfig is the config for the Shuffle processor.
type ShuffleConfig struct {
	// A list of channels (with renames possibly) that the processor will pass along.
	// Required.
	Channels []ShuffleChannelConfig `yaml:"channels" json:"channels"`
}

// Validate ...
func (c ShuffleConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Channels, validation.Required),
	)
}

// ShuffleChannelConfig is a part of ShuffleConfig.
type ShuffleChannelConfig struct {
	// The name of a channel to process.
	// Required.
	Channel string `yaml:"channel" json:"channel"`
	// If not empty, the channel will be outputted under this name.
	RenameTo string `yaml:"rename_to" json:"rename_to"`
}

// Validate ...
func (c ShuffleChannelConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Channel, validation.Required),
	)
}

func (pf *coreProcFactory) makeShuffle(options ShuffleConfig) parsed.Value[parsed.Unit, processor.Provider] {
	return parsed.Ok(func(parsed.Unit) (processor.Provider, error) {
		return pf.procCreator.NewShuffle(
			lo.Map(options.Channels, func(chc ShuffleChannelConfig, _ int) processor.ShuffleRule {
				return processor.ShuffleRule{
					Channel: chc.Channel,
					As:      chc.RenameTo,
				}
			})...,
		), nil
	})
}

// MapConfig is the config for the Map processor.
type MapConfig struct {
	// Channels is a list of channels to compute.
	// Required.
	Channels []MapExpressionBindingConfig `yaml:"channels" json:"channels"`
}

// Validate ...
func (c MapConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Channels, validation.Required),
	)
}

// MapExpressionBindingConfig is a part of MapConfig.
type MapExpressionBindingConfig struct {
	// Channel is the name of an output channel.
	// Required.
	Channel string `yaml:"channel" json:"channel"`
	// Expression is an expression which will be evaluated and whose result
	// will be the value sent to the output channel.
	// Required.
	// Must evaluate to a float64 value.
	//
	// Identifiers accessible from it:
	//   - `time` - timestamp in milliseconds (float64)
	//   - `ch` -  values by channel name (map[string]float64)
	//   - (and a set of the standard math functions and constants)
	Expression string `yaml:"expression" json:"expression"`
}

// Validate ...
func (c MapExpressionBindingConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Channel, validation.Required),
		validation.Field(&c.Expression, validation.Required),
	)
}

func (pf *coreProcFactory) makeMap(options MapConfig) parsed.Value[parsed.Unit, processor.Provider] {
	return parsed.Ok(func(parsed.Unit) (processor.Provider, error) {
		return pf.procCreator.NewMap(
			lo.Map(
				options.Channels,
				func(ebc MapExpressionBindingConfig, _ int) processor.ExprBinding {
					return processor.ExprBinding{
						OutputChannel: ebc.Channel,
						ExprString:    ebc.Expression,
					}
				}),
		)
	})
}

// FilterConfig is the config for the Filter processor.
type FilterConfig struct {
	// Filter is a predicate expression which will be evaluated and, if
	// the result is true, all the input data will be sent to the output
	// unnchanged. In case it evaluates to false or not all channels
	// referenced from it are present, there will be no output.
	// Required.
	// Must evaluate to a bool value.
	//
	// Identifiers accessible from it:
	//   - `time` - timestamp in milliseconds (float64)
	//   - `ch` -  values by channel name (map[string]float64)
	//   - (and a set of the standard math functions and constants)
	Predicate string `yaml:"predicate" json:"predicate"`
}

// Validate ...
func (c FilterConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Predicate, validation.Required),
	)
}

func (pf *coreProcFactory) makeFilter(options FilterConfig) parsed.Value[parsed.Unit, processor.Provider] {
	return parsed.Ok(func(parsed.Unit) (processor.Provider, error) {
		return pf.procCreator.NewFilter(options.Predicate)
	})
}

func (pf *coreProcFactory) procList(
	cfgs []WYN[ProcessorConfig],
	f func(...processor.Provider) processor.Provider,
) parsed.Value[parsed.Unit, processor.Provider] {
	pprocs := lo.Map(cfgs, func(pcfg WYN[ProcessorConfig], i int) parsed.Value[parsed.Unit, processor.Provider] {
		pprov := ifNoError(
			validate(pcfg.Val),
			func() parsed.Value[parsed.Unit, processor.Provider] {
				return pf.Make(pcfg.Val.Kind, pcfg.Val.Options)
			},
		)

		pprov = pprov.MapErrs(
			AddErrorContextFromNode(fmt.Sprintf("%v:processor", i), pcfg.N),
		)

		return parsed.Map(
			pprov,
			func(prov processor.Provider) (processor.Provider, error) {
				return processor.AddErrorContext(
					prov,
					ErrorContextFromNode("processor", pcfg.N),
				), nil
			},
		)
	})

	return parsed.Map(
		parsed.Transpose(pprocs),
		func(provs []processor.Provider) (processor.Provider, error) {
			return f(provs...), nil
		})
}

func (pf *coreProcFactory) windowWithTZOffset(size time.Duration) th.Window {
	return th.
		WindowOfSize(size).
		WithTimezoneOffset(pf.tzOffset)
}
