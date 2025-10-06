package thingenix

import (
	"encoding/json"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

// Config ...
type Config struct {
	Endpoint string `json:"endpoint"`
	Token    string `json:"token"`

	DeviceExtID string `json:"device_external_id"`
	Context     string `json:"context"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Endpoint, validation.Required, is.URL),
		validation.Field(&c.Token, validation.Required),
		validation.Field(&c.DeviceExtID, validation.Required),
		validation.Field(&c.Context, validation.Required),
	)
}

// NewConfigFromJSON ...
func NewConfigFromJSON(in json.RawMessage) (cfg Config, err error) {
	return cfg, json.Unmarshal(in, &cfg)
}
