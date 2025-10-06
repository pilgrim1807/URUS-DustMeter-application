package config

import (
	"encoding/json"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// Format ...
type Format string

const (
	// FormatPPM ...
	FormatPPM Format = "PPM"

	// FormatMgM3 ...
	FormatMgM3 Format = "mg/m^3"

	// FormatPPMAndMgM3 ...
	FormatPPMAndMgM3 Format = "PPM_and_mg/m^3"
)

// Config ...
type Config struct {
	PortName string `json:"port_name"`
	Format   Format `json:"format"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PortName, validation.Required),
		validation.Field(&c.Format, validation.Required, validation.In(FormatPPM, FormatMgM3, FormatPPMAndMgM3)),
	)
}

// NewFromJSON ...
func NewFromJSON(opts json.RawMessage) (cfg Config, err error) {
	return cfg, json.Unmarshal(opts, &cfg)
}
