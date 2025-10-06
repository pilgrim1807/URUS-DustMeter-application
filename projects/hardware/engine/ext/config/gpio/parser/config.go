package parser

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/samber/lo"

	"urus.city/projects/hardware/engine/config"
)

const (
	modeInput      = "input"
	modeOutput     = "output"
	modeFakeInput  = "fake_input"
	modeFakeOutput = "fake_output"
)

func isFakeMode(mode string) bool {
	return lo.Contains([]string{modeFakeInput, modeFakeOutput}, mode)
}

func isInputMode(mode string) bool {
	return lo.Contains([]string{modeInput, modeFakeInput}, mode)
}

func isOutputMode(mode string) bool {
	return lo.Contains([]string{modeOutput, modeFakeOutput}, mode)
}

// Config is the config for the gpio inputs.
type Config = []config.WYN[GPIOConfig]

// GPIOConfig is the config for named gpio input.
type GPIOConfig struct {
	// Name is a user defined name of the input.
	// Required. Must be unique among the inputs.
	Name string `yaml:"name" json:"name"`
	// Chip is the number of the gpiochip device in linux kernel.
	// Optional. If not set the gpiochip0 device will be used.
	Chip int `yaml:"chip" json:"chip"`
	// Offset is the offset (or pin number) on the gpiochip device.
	// Required.
	Offset int `yaml:"offset" json:"offset"`
	// Mode sets the mode of operation for gpio.
	// Enum. Can be set as `input`, `output`, `fake_input`, `fake_output`.
	// Required.
	Mode string `yaml:"mode" json:"mode"`
	// FakeValueFilename is the filename of a file containing value which will
	// be read by a fake GPIO input. The file must contain a single base10 int
	// value.
	// Required when Mode is 'fake_input'.
	FakeValueFilename string `yaml:"fake_value_filename" json:"fake_value_filename"`
}

// Validate validates the config.
func (c GPIOConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Name, validation.Required),
		validation.Field(
			&c.Mode,
			validation.Required,
			validation.In(
				modeInput,
				modeOutput,
				modeFakeInput,
				modeFakeOutput,
			),
		),
		validation.Field(
			&c.FakeValueFilename,
			validation.When(c.Mode == modeFakeInput, validation.Required),
		),
	)
}
