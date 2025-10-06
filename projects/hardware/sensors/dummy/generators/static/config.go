package static

import (
	"encoding/json"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// Config ...
type Config struct {
	Value float64 `json:"value"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Value, validation.Required),
	)
}

// NewFromJSON ...
func NewFromJSON(in json.RawMessage) (cfg Config, err error) {
	return cfg, json.Unmarshal(in, &cfg)
}
