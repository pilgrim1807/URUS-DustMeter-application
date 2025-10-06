package parser

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/engine/config"
)

// Config contains a ports configuration
type Config = []config.WYN[PortConfig]

// PortConfig contains configuration for named port.
type PortConfig struct {
	// Name is a user defined name of the port.
	// Required. Must be unique amongs the ports.
	Name string `yaml:"name" json:"name"`
	// Device name and path in operating system e.g. /dev/ttyS0.
	// Required.
	Device string `yaml:"device" json:"device"`
	// BaudRate the port baud rate.
	// Required.
	BaudRate serial.BaudRate `yaml:"baud_rate" json:"baud_rate"`
	// DataBits the number of data bits in each character.
	// Required.
	DataBits serial.DataBits `yaml:"data_bits" json:"data_bits"`
	// StopBits the number of stop bits in each character
	// Required.
	StopBits serial.StopBits `yaml:"stop_bits" json:"stop_bits"`
	// ParityMode the parity mode.
	// Required. Must be one of "none", "odd" or "even"
	ParityMode serial.ParityMode `yaml:"parity_mode" json:"parity_mode"`
	// ReadTimeout sets maximum time to wait for answer from a device.
	// Optional but may be required for some drivers. E.g. for davis weather
	// stations must be set to 2-3 seconds. Refer to device own manual to set this to
	// correct value.
	ReadTimeout time.Duration `yaml:"read_timeout" json:"read_timeout"`
}

// Validate ...
func (c PortConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Name, validation.Required),
		validation.Field(&c.Device, validation.Required),
		validation.Field(&c.BaudRate, validation.Required, validation.In(
			serial.BaudRate50, serial.BaudRate75, serial.BaudRate110, serial.BaudRate134,
			serial.BaudRate150, serial.BaudRate200, serial.BaudRate300, serial.BaudRate600,
			serial.BaudRate1200, serial.BaudRate1800, serial.BaudRate2400, serial.BaudRate4800,
			serial.BaudRate7200, serial.BaudRate9600, serial.BaudRate14400, serial.BaudRate19200,
			serial.BaudRate28800, serial.BaudRate38400, serial.BaudRate57600, serial.BaudRate76800,
			serial.BaudRate115200, serial.BaudRate230400,
		)),
		validation.Field(&c.DataBits, validation.Required, validation.In(serial.DataBits8)),
		validation.Field(&c.StopBits, validation.Required, validation.In(serial.StopBits1)),
		validation.Field(&c.ParityMode, validation.Required, validation.In(serial.ParityModeNone, serial.ParityModeOdd, serial.ParityModeEven)),
	)
}
