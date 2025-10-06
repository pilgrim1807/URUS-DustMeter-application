package config

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/engine/config"
)

// Config is the thermo service config parseble by Parser.
type Config struct {
	// TemperatureSources is a list of named top-level sources.
	TemperatureSources []config.WYN[TemperatureSourceConfig] `yaml:"sources" json:"sources"`
	// HeaterConfig is the config for heater.
	// Required.
	HeaterConfig config.WYN[HeaterConfig] `yaml:"heater" json:"heater"`
	// The interval used to send ticks to determine if configured data sources don't
	// supply any data.
	// Optional. Default value is set to 60 seconds.
	DataWatchdogTickInterval time.Duration `yaml:"data_watchdog_tick_interval" json:"data_watchdog_tick_interval"`
}

// TemperatureSourceConfig is the config for a temperature source.
type TemperatureSourceConfig struct {
	// Name of the temperature source.
	// Required. Must be unique amongs the sources.
	Name string `yaml:"name" json:"name"`
	// Enum. One of the source kinds known in the context. Used by source factories.
	// Required.
	Kind string `yaml:"kind" json:"kind"`
	// Passed to source factories along with Kind.
	Options yaml.Node `yaml:"options" json:"options"`
}

// Validate ...
func (c TemperatureSourceConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Name, validation.Required),
		validation.Field(&c.Kind, validation.Required),
	)
}

// ConditionConfig is the config for conditions used to controll the heater.
type ConditionConfig struct {
	Channel   string
	Threshold float64
	Required  bool
	Condition string
}

// Validate ...
func (c ConditionConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Channel, validation.Required),
		validation.Field(&c.Condition, validation.Required),
	)
}

// HeaterConfig is the config for heater control sink.
type HeaterConfig struct {
	Conditions config.WYN[[]config.WYN[ConditionConfig]] `yaml:"conditions" json:"conditions"`

	// GPIOOutputName is a name of the gpio pin controlling the heater.
	// Required.
	GPIOOutputName string `yaml:"gpio_output_name" json:"gpio_output_name"`
	// DataTimeout data timeout used to switch off the heater.
	DataTimeout time.Duration `yaml:"data_timeout" json:"data_timeout"`
}

// Validate ...
func (c HeaterConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.GPIOOutputName, validation.Required),
	)
}
