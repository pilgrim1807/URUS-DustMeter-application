package mosreg

import (
	"encoding/json"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

// StringSet ...
type StringSet map[string]struct{}

// UnmarshalJSON ...
func (s StringSet) UnmarshalJSON(in []byte) error {
	slice := []string{}
	err := json.Unmarshal(in, &slice)
	if err != nil {
		return err
	}

	for _, v := range slice {
		s[v] = struct{}{}
	}
	return nil
}

// Config ...
type Config struct {
	DeviceExtID     string        `json:"device_external_id"`
	Endpoint        string        `json:"endpoint"`
	HTTPTimeout     time.Duration `json:"http_timeout_ns"`
	Schema          string        `json:"schema"`
	SensorWhitelist StringSet     `json:"sensor_whitelist"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.DeviceExtID, validation.Required),
		validation.Field(&c.Endpoint, validation.Required, is.URL),
		validation.Field(&c.HTTPTimeout, validation.Required, validation.Max(30*time.Second)),
		validation.Field(&c.Schema, validation.Required, validation.In("v1", "v2")),
		validation.Field(&c.SensorWhitelist, validation.Required),
	)
}

// NewConfigFromJSON ...
func NewConfigFromJSON(in json.RawMessage) (Config, error) {
	cfg := Config{
		SensorWhitelist: StringSet{},
	}

	return cfg, json.Unmarshal(in, &cfg)
}
