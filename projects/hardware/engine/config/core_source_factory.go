package config

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"gopkg.in/yaml.v3"

	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/source"
)

type coreSourceFactory struct {
	cfact.Factory[parsed.Unit, source.RunnableSource]

	pollableSourceFactory cfact.Factory[parsed.Unit, source.PollableSource]
	sourceCreator         coreSourceCreator
}

var _ cfact.Factory[parsed.Unit, source.RunnableSource] = (*coreSourceFactory)(nil)

type coreSourceCreator interface {
	NewPoller(map[string]source.PollableSource, time.Duration, bool) (source.RunnableSource, error)
}

// NewCoreSourceFactory is the core source factory.
// The only source kind it provides on its own is 'poller'. A make request with
// any other kind will be delegated to innerSourceFactory.
func NewCoreSourceFactory(
	innerSourceFactory cfact.Factory[parsed.Unit, source.RunnableSource],
	pollableSourceFactory cfact.Factory[parsed.Unit, source.PollableSource],
) cfact.Factory[parsed.Unit, source.RunnableSource] {
	return newCoreSourceFactoryWithSourceCreator(
		innerSourceFactory,
		pollableSourceFactory,
		&sourceCreatorImpl{},
	)
}

func newCoreSourceFactoryWithSourceCreator(
	innerSourceFactory cfact.Factory[parsed.Unit, source.RunnableSource],
	pollableSourceFactory cfact.Factory[parsed.Unit, source.PollableSource],
	sourceCreator coreSourceCreator,
) cfact.Factory[parsed.Unit, source.RunnableSource] {
	sf := &coreSourceFactory{
		pollableSourceFactory: pollableSourceFactory,
		sourceCreator:         sourceCreator,
	}

	sf.Factory = cfact.TryInOrder(
		sf.ownFactory(),
		innerSourceFactory,
	)

	return sf
}

func (sf *coreSourceFactory) ownFactory() cfact.Factory[parsed.Unit, source.RunnableSource] {
	return cfact.MapFactory[parsed.Unit, source.RunnableSource]{
		"poller": cfact.MapParams(sf.makePoller),
	}
}

// PollerConfig is the config for the Poller source.
type PollerConfig struct {
	// Interval with which the poller will be run.
	// Required. Must be > 0.
	PollInterval time.Duration `yaml:"poll_interval" json:"poll_interval"`
	// StopOnError if set to true will stop poller on first error from any pollable source.
	// Otherwise it will just log an error and continue to poll next configured source.
	// Optional. Default false.
	StopOnError bool `yaml:"stop_on_error" json:"stop_on_error"`
	// A list of pollable source configs.
	// Required.
	Sources []WYN[PollableSourceConfig] `yaml:"sources" json:"sources"`
}

// Validate ...
func (c PollerConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PollInterval, validation.Required, validation.Min(0).Exclusive()),
		validation.Field(&c.Sources, validation.Required),
	)
}

// PollableSourceConfig is the config for the PollableSource.
type PollableSourceConfig struct {
	// Name of the pollable source.
	// Required. Must be unique amongs the pollable sources within one poller.
	Name string `yaml:"name" json:"name"`
	// Enum. One of the pollable source kinds known in the context. Used by
	// pollable source factories.
	// Required.
	Kind string `yaml:"kind" json:"kind"`
	// Passed to pollable source factories along with Kind.
	Options yaml.Node `yaml:"options" json:"options"`
}

// Validate ...
func (c PollableSourceConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Name, validation.Required),
		validation.Field(&c.Kind, validation.Required),
	)
}

func (sf *coreSourceFactory) makePoller(options PollerConfig) parsed.Value[parsed.Unit, source.RunnableSource] {
	psrcs := ParseMapFromList(
		options.Sources,
		"pollable_source",
		func(psCfg PollableSourceConfig, ec *ErrorContext) (
			parsed.Value[parsed.Unit, source.PollableSource], string,
		) {
			psrc := sf.pollableSourceFactory.Make(psCfg.Kind, psCfg.Options)

			return psrc, psCfg.Name
		},
	)

	return parsed.Map(
		psrcs,
		func(pssMap map[string]source.PollableSource) (source.RunnableSource, error) {
			return sf.sourceCreator.NewPoller(
				pssMap,
				options.PollInterval,
				options.StopOnError,
			)
		},
	)
}
