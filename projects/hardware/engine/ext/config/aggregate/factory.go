package aggregate

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/samber/lo"

	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	maggr "urus.city/projects/hardware/engine/ext/math/aggregate"
	"urus.city/projects/hardware/engine/processor"
)

type aggrFactory struct {
	cfact.Factory[parsed.Unit, processor.AggregateProvider]

	aggrCreator aggrCreator
}

var _ cfact.Factory[parsed.Unit, processor.AggregateProvider] = (*aggrFactory)(nil)

type aggrCreator interface {
	NewMean(maggr.MeanParams) (processor.AggregateProvider, error)
	NewMinMax(maggr.MinMaxParams) (processor.AggregateProvider, error)
}

// NewAggregateFactory returns a factory with all known window aggregates.
func NewAggregateFactory() cfact.Factory[parsed.Unit, processor.AggregateProvider] {
	return newAggrFactoryWithAggrCreator(&aggrCreatorImpl{})
}

func newAggrFactoryWithAggrCreator(aggrCreator aggrCreator) cfact.Factory[parsed.Unit, processor.AggregateProvider] {
	pf := &aggrFactory{
		aggrCreator: aggrCreator,
	}

	pf.Factory = cfact.MapFactory[parsed.Unit, processor.AggregateProvider]{
		"math::mean":   cfact.MapParams(pf.makeMean),
		"math::minmax": cfact.MapParams(pf.makeMinMax),
	}

	return pf
}

// MeanConfig is the config for the math::Mean aggregate.
type MeanConfig struct {
	// Minimum samples in one window to count it as valid.
	// Must be >= 0. Default is 0.
	MinSamples int `yaml:"min_samples" json:"min_samples"`
	// Channels to calculate mean values for.
	// Required.
	Channels []MeanChannelConfig `yaml:"channels" json:"channels"`
}

// Validate ...
func (c MeanConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.MinSamples, validation.Min(0)),
		validation.Field(&c.Channels, validation.Required),
	)
}

// MeanChannelConfig is a part of MeanConfig.
type MeanChannelConfig struct {
	// Input channel name.
	// Required.
	In string `yaml:"in" json:"in"`
	// Output channel name.
	// Required.
	Out string `yaml:"out" json:"out"`
}

// Validate ...
func (c MeanChannelConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.In, validation.Required),
		validation.Field(&c.Out, validation.Required),
	)
}

func (pf *aggrFactory) makeMean(acfg MeanConfig) parsed.Value[parsed.Unit, processor.AggregateProvider] {
	return parsed.Ok(
		func(parsed.Unit) (processor.AggregateProvider, error) {
			return pf.aggrCreator.NewMean(maggr.MeanParams{
				MinSamples: uint(acfg.MinSamples),
				Channels: lo.Map(acfg.Channels, func(acfg MeanChannelConfig, _ int) maggr.MeanChannelConfig {
					return maggr.MeanChannelConfig{
						In:  acfg.In,
						Out: acfg.Out,
					}
				}),
			})
		},
	)
}

// MinMaxConfig is the config for the math::minmax aggregate.
type MinMaxConfig struct {
	// Channels to calculate min and max values for.
	// Required.
	Channels []MinMaxChannelConfig `yaml:"channels" json:"channels"`
}

// Validate ...
func (c MinMaxConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Channels, validation.Required),
	)
}

// MinMaxChannelConfig is a part of MinMaxConfig.
type MinMaxChannelConfig struct {
	// Input channel name.
	// Required.
	In string `yaml:"in" json:"in"`
	// OutMin output channel name for min values.
	// Required.
	OutMin string `yaml:"out_min" json:"out_min"`
	// OutMax output channel name for max values.
	// Required.
	OutMax string `yaml:"out_max" json:"out_max"`
}

// Validate ...
func (c MinMaxChannelConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.In, validation.Required),
		validation.Field(&c.OutMin, validation.Required),
		validation.Field(&c.OutMax, validation.Required),
	)
}

func (pf *aggrFactory) makeMinMax(acfg MinMaxConfig) parsed.Value[parsed.Unit, processor.AggregateProvider] {
	return parsed.Ok(
		func(parsed.Unit) (processor.AggregateProvider, error) {
			return pf.aggrCreator.NewMinMax(maggr.MinMaxParams{
				Channels: lo.Map(acfg.Channels, func(acfg MinMaxChannelConfig, _ int) maggr.MinMaxChannelConfig {
					return maggr.MinMaxChannelConfig{
						In:     acfg.In,
						OutMin: acfg.OutMin,
						OutMax: acfg.OutMax,
					}
				}),
			})
		},
	)
}
