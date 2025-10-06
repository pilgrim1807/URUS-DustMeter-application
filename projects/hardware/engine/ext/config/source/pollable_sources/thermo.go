package pollable_sources

import (
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/ext/source/thermo"
	"urus.city/projects/hardware/engine/source"
)

// ThermoSourceConfig is the configuration for thermo client source
type ThermoSourceConfig struct{}

// Validate ...
func (c ThermoSourceConfig) Validate() error {
	return nil
}

// NewThermoSourceFactoryFn creates factory function for thermo service client pollable source.
func NewThermoSourceFactoryFn(
	client thermo.Client,
	creatorFn func(client thermo.Client) (source.PollableSource, error),
) FactoryFn[ThermoSourceConfig, parsed.Unit, source.PollableSource] {
	return func(cfg ThermoSourceConfig) parsed.Value[parsed.Unit, source.PollableSource] {
		return parsed.Ok(
			func(parsed.Unit) (source.PollableSource, error) {
				return creatorFn(client)
			},
		)
	}
}
