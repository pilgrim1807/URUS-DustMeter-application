package pollable_sources

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/benetech/gm1356"
)

// GM1356SourceConfig is the configuration for linux cpu stats source
type GM1356SourceConfig struct {
	// Device is the name of a hidraw device file.
	// Required.
	Device string `yaml:"device" json:"device"`
}

// Validate ...
func (c GM1356SourceConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Device, validation.Required),
	)
}

// NewGM1356SourceFactoryFn creates factory function for Benetech GM1356 sound level monitor pollable source.
func NewGM1356SourceFactoryFn(
	newHidRawDevice func(string) gm1356.HIDRawDevice,
	creatorFn func(gm1356.HIDRawDevice) (source.PollableSource, error),
) FactoryFn[GM1356SourceConfig, parsed.Unit, source.PollableSource] {
	return func(cfg GM1356SourceConfig) parsed.Value[parsed.Unit, source.PollableSource] {
		return parsed.Ok(
			func(parsed.Unit) (source.PollableSource, error) {
				return creatorFn(
					newHidRawDevice(cfg.Device),
				)
			},
		)
	}
}
