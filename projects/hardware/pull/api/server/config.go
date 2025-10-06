package server

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"urus.city/projects/hardware/pull/tsdbregistry"
)

// Config is the API Server cofiguration.
type Config struct {
	ScalarDatabases []tsdbregistry.ExposedTSDB[float64]
	Token           string
}

// Validate validates config.
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Token, validation.Required),
	)
}
