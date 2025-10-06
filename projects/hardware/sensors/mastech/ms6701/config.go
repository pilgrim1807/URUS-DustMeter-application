package ms6701

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"urus.city/projects/hardware/blinker/actions/gpio"
)

// Config ...
type Config struct {
	VoltageInput Input
	PowerOutput  gpio.Output
	PowerSwitch  gpio.Output
	ModeSwitch   gpio.Output
	RangeSwitch  gpio.Output
}

// Validate ...
func (cfg *Config) Validate() error {
	return validation.ValidateStruct(
		cfg,
		validation.Field(&cfg.VoltageInput, validation.Required),
		validation.Field(&cfg.PowerOutput, validation.Required),
		validation.Field(&cfg.PowerSwitch, validation.Required),
		validation.Field(&cfg.ModeSwitch, validation.Required),
		validation.Field(&cfg.RangeSwitch, validation.Required),
	)
}
