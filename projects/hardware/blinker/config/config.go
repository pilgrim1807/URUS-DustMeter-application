package config

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	ecfg "urus.city/projects/hardware/engine/config"
)

// Config is the blinker service config parsed by Parser.
type Config struct {
	// Sources is a list of named top-level sources.
	Sources []ecfg.WYN[ecfg.SourceConfig] `yaml:"sources" json:"sources"`

	// PowerLED is the power LED config.
	// Required.
	PowerLED ecfg.WYN[PowerLEDConfig] `yaml:"power_led" json:"power_led"`
}

// LEDBaseConfig is the base config part which is present in all LED configs.
type LEDBaseConfig struct {
	// GPIOOuptputName is the name of a GPIO output.
	// Required.
	GPIOOuptputName string `yaml:"gpio_output_name" json:"gpio_output_name"`
}

// Validate ...
func (c LEDBaseConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.GPIOOuptputName, validation.Required),
	)
}

// PowerLEDConfig is the power LED config.
type PowerLEDConfig struct {
	LEDBaseConfig `yaml:",inline"`

	// ExtPowerChannel is the channel which will be used as a source of
	// information about the presence of external power.
	// '0' is interpreted as 'false', all other values – as 'true'.
	// Required.
	ExtPowerChannel string `yaml:"ext_power_channel" json:"ext_power_channel"`

	// LowBatteryChannel is the channel which will be used as a source of
	// information about low battery level.
	// '0' is interpreted as 'false', all other values – as 'true'.
	// Required.
	LowBatteryChannel string `yaml:"low_battery_channel" json:"low_battery_channel"`
}

// Validate ...
func (c PowerLEDConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.LEDBaseConfig),
		validation.Field(&c.ExtPowerChannel, validation.Required),
		validation.Field(&c.LowBatteryChannel, validation.Required),
	)
}
