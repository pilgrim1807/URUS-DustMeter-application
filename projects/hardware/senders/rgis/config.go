package rgis

import (
	"encoding/json"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

// SensorInfo ...
type SensorInfo struct {
	AgentName string  `json:"agent_name"`
	Formula   string  `json:"formula"`
	PDK       float64 `json:"pdk"`
	UnitName  string  `json:"unit_name"`
}

// Validate ...
func (si SensorInfo) Validate() error {
	return validation.ValidateStruct(&si,
		validation.Field(&si.AgentName, validation.Required),
		validation.Field(&si.Formula, validation.Required),
		validation.Field(&si.UnitName, validation.Required),
	)
}

// Config ...
type Config struct {
	Endpoint    string                `json:"endpoint"`
	HTTPTimeout time.Duration         `json:"http_timeout_ns"`
	PostID      string                `json:"post_id"`
	Sensors     map[string]SensorInfo `json:"sensors"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Endpoint, validation.Required, is.URL),
		validation.Field(&c.HTTPTimeout, validation.Required, validation.Max(30*time.Second)),
		validation.Field(&c.PostID, validation.Required),
		validation.Field(&c.Sensors, validation.Required),
	)
}

// NewConfigFromJSON ...
func NewConfigFromJSON(in json.RawMessage) (cfg Config, err error) {
	return cfg, json.Unmarshal(in, &cfg)
}
