package http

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
	DeviceExtID         string            `json:"device_ext_id"`
	Endpoint            string            `json:"endpoint"`
	Method              string            `json:"method"`
	GetParameterName    string            `json:"get_parameter_name"`
	Schema              string            `json:"schema"`
	HTTPRequestHeaders  map[string]string `json:"http_headers"`
	MaxSensorsPerPacket uint64            `json:"max_sensors_per_packet"`
	SensorWhitelist     StringSet         `json:"sensor_whitelist"`

	HTTPTimeout time.Duration `json:"http_timeout_ns"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.DeviceExtID, validation.Required),
		validation.Field(&c.Endpoint, validation.Required, is.URL),
		validation.Field(&c.Method, validation.Required, validation.In("POST", "PUT", "GET")),
		validation.Field(&c.GetParameterName, validation.When(c.Method == "GET", validation.Required.Error("get_parameter_name is required when method == GET"))),
		validation.Field(&c.HTTPTimeout, validation.Required, validation.Max(30*time.Second)),
		validation.Field(&c.Schema, validation.Required, validation.In(
			"mosreg_v1_json",
			"mosreg_v2_json",
			"thingenix",
		)),
		validation.Field(&c.HTTPTimeout, validation.Required, validation.Max(30*time.Second)),
	)
}

// NewConfigFromJSON ...
func NewConfigFromJSON(in json.RawMessage) (Config, error) {
	cfg := Config{
		SensorWhitelist: StringSet{},
	}

	return cfg, json.Unmarshal(in, &cfg)
}
