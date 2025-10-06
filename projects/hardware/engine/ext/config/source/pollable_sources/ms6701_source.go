package pollable_sources

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/mastech/ms6701"
)

// MS6701Config is the configuration for Mastech MS6701 digital sound level meter.
type MS6701Config struct {
	// PowerOutput is the name of a gpio pin controlling the power output.
	// Required.
	PowerOutput string `yaml:"power_output" json:"power_output"`
	// PowerBtnOutput is the name of a gpio pin controlling the power button.
	// Required.
	PowerBtnOutput string `yaml:"power_button_output" json:"power_button_output"`
	// ModeBtnOutput is the name of a gpio pin controlling the mode switch button.
	// Required.
	ModeBtnOutput string `yaml:"mode_button_output" json:"mode_button_output"`
	// RangeBtnOutput is the name of a gpio pin controlling range selct button.
	// Required.
	RangeBtnOutput string `yaml:"range_button_output" json:"range_button_output"`
	// ADCInput is the name of an ADC input from which to read sound level values.
	// Required.
	ADCInput string `yaml:"adc_input" json:"adc_input"`
	// ADCChannel is the number of channel in adc input.
	// Optional.
	ADCChannel int `yaml:"adc_channel" json:"adc_channel"`
}

// Validate ...
func (c MS6701Config) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.PowerOutput, validation.Required),
		validation.Field(&c.PowerBtnOutput, validation.Required),
		validation.Field(&c.ModeBtnOutput, validation.Required),
		validation.Field(&c.RangeBtnOutput, validation.Required),
		validation.Field(&c.ADCInput, validation.Required),
	)
}

// NewMS6701FactoryFn creates factory function for mastech::ms6701 pollable source.
func NewMS6701FactoryFn(gpio GPIO, adc ADCInputProvider, creatorFn func(cfg ms6701.Config) (source.PollableSource, error)) FactoryFn[MS6701Config, parsed.Unit, source.PollableSource] {
	return func(params MS6701Config) parsed.Value[parsed.Unit, source.PollableSource] {
		pwrOutput, err := gpio.GetOutput(params.PowerOutput)
		if err != nil {
			return parsed.Err[parsed.Unit, source.PollableSource](err)
		}

		powerBtn, err := gpio.GetOutput(params.PowerBtnOutput)
		if err != nil {
			return parsed.Err[parsed.Unit, source.PollableSource](err)
		}

		modeBtn, err := gpio.GetOutput(params.ModeBtnOutput)
		if err != nil {
			return parsed.Err[parsed.Unit, source.PollableSource](err)
		}

		rangeBtn, err := gpio.GetOutput(params.RangeBtnOutput)
		if err != nil {
			return parsed.Err[parsed.Unit, source.PollableSource](err)
		}

		input, err := adc.GetInput(params.ADCInput, params.ADCChannel)
		if err != nil {
			return parsed.Err[parsed.Unit, source.PollableSource](err)
		}

		return parsed.Ok(
			func(parsed.Unit) (source.PollableSource, error) {
				return creatorFn(ms6701.Config{
					VoltageInput: input,
					PowerOutput:  pwrOutput,
					PowerSwitch:  powerBtn,
					ModeSwitch:   modeBtn,
					RangeSwitch:  rangeBtn,
				})
			},
		)
	}
}
