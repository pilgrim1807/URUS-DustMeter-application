package dummy

import (
	"encoding/json"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// Config ...
type Config struct {
	MetricName string          `json:"metric_name"`
	Generator  string          `json:"generator"`
	Options    json.RawMessage `json:"options"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.MetricName, validation.Required),
		validation.Field(&c.Generator, validation.Required, validation.In("static", "random")),
	)
}

// NewFromJSON ...
func NewFromJSON(in json.RawMessage) (cfg Config, err error) {
	return cfg, json.Unmarshal(in, &cfg)
}
