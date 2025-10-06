package pollable_sources

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"gopkg.in/yaml.v3"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/source"
)

// InnerSourceConfig is the configuration for a source wrapped inside delayed source.
type InnerSourceConfig struct {
	Kind    string    `yaml:"kind" json:"kind"`
	Options yaml.Node `yaml:"options" json:"options"`
}

// Validate ...
func (c InnerSourceConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Kind, validation.Required),
	)
}

// DelayedSourceConfig is the configuration for a delayed source.
type DelayedSourceConfig struct {
	Delay       time.Duration     `yaml:"delay" json:"delay"`
	InnerSource InnerSourceConfig `yaml:"source" json:"source"`
}

// Validate ...
func (c DelayedSourceConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Delay, validation.Required),
		validation.Field(&c.InnerSource),
	)
}

// NewDelayedSourceFactoryFn creates factory function for delayed pollable source.
func NewDelayedSourceFactoryFn(
	f cfact.Factory[parsed.Unit, source.PollableSource],
	creatorFn func(source.PollableSource, time.Duration) (source.PollableSource, error),
) FactoryFn[DelayedSourceConfig, parsed.Unit, source.PollableSource] {
	return func(cfg DelayedSourceConfig) parsed.Value[parsed.Unit, source.PollableSource] {
		pInnerSource := f.Make(cfg.InnerSource.Kind, cfg.InnerSource.Options)
		if pInnerSource.ParseError() != nil {
			return pInnerSource
		}

		return parsed.Ok(
			func(parsed.Unit) (source.PollableSource, error) {
				innerSource, err := pInnerSource.Build(parsed.U)
				if err != nil {
					return nil, err
				}

				return creatorFn(innerSource, cfg.Delay)
			},
		)
	}
}
