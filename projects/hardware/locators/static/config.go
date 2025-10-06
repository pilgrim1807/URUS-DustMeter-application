package static

import (
	"encoding/json"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// Config ...
type Config struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Latitude, validation.Required, validation.Min(-90.0), validation.Max(90.0)),
		validation.Field(&c.Longitude, validation.Required, validation.Min(-180.0), validation.Max(180.0)),
	)
}

// NewConfigFromJSON ...
func NewConfigFromJSON(in json.RawMessage) (cfg Config, err error) {
	return cfg, json.Unmarshal(in, &cfg)
}
