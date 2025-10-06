package config

import (
	"encoding/json"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// Config ...
type Config struct {
	PortName string `json:"port_name"`
	Address  uint8  `json:"address"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PortName, validation.Required),
		validation.Field(&c.Address, validation.Required),
	)
}

// NewFromJSON ...
func NewFromJSON(opts json.RawMessage) (cfg Config, err error) {
	return cfg, json.Unmarshal(opts, &cfg)
}
