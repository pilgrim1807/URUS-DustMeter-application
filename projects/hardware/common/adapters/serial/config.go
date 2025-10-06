package serial

import (
	"encoding/json"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// BaudRate ...
	BaudRate uint32

	// DataBits ...
	DataBits uint8

	// StopBits ...
	StopBits uint8

	// ParityMode ...
	ParityMode string

	// ReadTimeout ...
	ReadTimeout time.Duration
)

const (
	// BaudRate50 ...
	BaudRate50 BaudRate = 50
	// BaudRate75 ...
	BaudRate75 BaudRate = 75

	// BaudRate110 ...
	BaudRate110 BaudRate = 110

	// BaudRate134 ...
	BaudRate134 BaudRate = 134

	// BaudRate150 ...
	BaudRate150 BaudRate = 150

	// BaudRate200 ...
	BaudRate200 BaudRate = 200

	// BaudRate300 ...
	BaudRate300 BaudRate = 300

	// BaudRate600 ...
	BaudRate600 BaudRate = 600

	// BaudRate1200 ...
	BaudRate1200 BaudRate = 1200

	// BaudRate1800 ...
	BaudRate1800 BaudRate = 1800

	// BaudRate2400 ...
	BaudRate2400 BaudRate = 2400

	// BaudRate4800 ...
	BaudRate4800 BaudRate = 4800

	// BaudRate7200 ...
	BaudRate7200 BaudRate = 7200

	// BaudRate9600 ...
	BaudRate9600 BaudRate = 9600

	// BaudRate14400 ...
	BaudRate14400 BaudRate = 14400

	// BaudRate19200 ...
	BaudRate19200 BaudRate = 19200

	// BaudRate28800 ...
	BaudRate28800 BaudRate = 28800

	// BaudRate38400 ...
	BaudRate38400 BaudRate = 38400

	// BaudRate57600 ...
	BaudRate57600 BaudRate = 57600

	// BaudRate76800 ...
	BaudRate76800 BaudRate = 76800

	// BaudRate115200 ...
	BaudRate115200 BaudRate = 115200

	// BaudRate230400 ...
	BaudRate230400 BaudRate = 230400

	// DataBits8 ...
	DataBits8 DataBits = 8

	// StopBits1 ...
	StopBits1 StopBits = 1

	// ParityModeNone ...
	ParityModeNone ParityMode = "none"

	// ParityModeOdd ...
	ParityModeOdd ParityMode = "odd"

	// ParityModeEven ...
	ParityModeEven ParityMode = "even"
)

// Config ...
type Config struct {
	PortName    string        `json:"port_name"`
	BaudRate    BaudRate      `json:"baud_rate"`
	DataBits    DataBits      `json:"data_bits"`
	StopBits    StopBits      `json:"stop_bits"`
	ParityMode  ParityMode    `json:"parity_mode"`
	ReadTimeout time.Duration `json:"read_timeout"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PortName, validation.Required),
		validation.Field(&c.BaudRate, validation.Required, validation.In(
			BaudRate50, BaudRate75, BaudRate110, BaudRate134,
			BaudRate150, BaudRate200, BaudRate300, BaudRate600,
			BaudRate1200, BaudRate1800, BaudRate2400, BaudRate4800,
			BaudRate7200, BaudRate9600, BaudRate14400, BaudRate19200,
			BaudRate28800, BaudRate38400, BaudRate57600, BaudRate76800,
			BaudRate115200, BaudRate230400,
		)),
		validation.Field(&c.DataBits, validation.Required, validation.In(DataBits8)),
		validation.Field(&c.StopBits, validation.Required, validation.In(StopBits1)),
		validation.Field(&c.ParityMode, validation.Required, validation.In(ParityModeNone, ParityModeOdd, ParityModeEven)),
	)
}

// NewConfigFromJSON ...
func NewConfigFromJSON(opts json.RawMessage) (cfg Config, err error) {
	return cfg, json.Unmarshal(opts, &cfg)
}
