package config

import (
	"encoding/json"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// Model ...
type Model string

const (
	// ModelPro is for Vantage Pro Weather station
	ModelPro Model = "Pro"

	// ModelPro2 is for Vantage Pro2 Weather station
	ModelPro2 Model = "Pro2"

	// ModelVue is for Vantage Vue Weather station
	ModelVue Model = "Vue"
)

// Config ...
type Config struct {
	PortName string `json:"port_name"`
	Model    Model  `json:"model"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PortName, validation.Required),
		validation.Field(&c.Model, validation.Required, validation.In(ModelPro, ModelPro2, ModelVue)),
	)
}

// NewFromJSON ...
func NewFromJSON(opts json.RawMessage) (cfg Config, err error) {
	return cfg, json.Unmarshal(opts, &cfg)
}
