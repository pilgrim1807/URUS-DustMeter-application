package gps

import (
	"encoding/json"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// Config ...
type Config struct {
	PortName string `json:"port_name"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PortName, validation.Required),
	)
}

// NewConfigFromJSON ...
func NewConfigFromJSON(in json.RawMessage) (cfg Config, err error) {
	return cfg, json.Unmarshal(in, &cfg)
}
