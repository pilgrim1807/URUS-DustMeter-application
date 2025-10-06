package dustmon

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"urus.city/projects/hardware/common/adapters/serial"
)

// Data format modes.
const (
	DataModeDefault  = "default"
	DataModeExtended = "extended"
)

// Config ...
type Config struct {
	Port serial.Serial
	Mode string
}

// Validate ...
func (c *Config) Validate() error {
	return validation.ValidateStruct(
		c,
		validation.Field(&c.Port, validation.Required),
		validation.Field(&c.Mode, validation.In(DataModeDefault, DataModeExtended)),
	)
}
