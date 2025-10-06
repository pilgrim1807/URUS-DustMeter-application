package serial

import (
	"time"

	"urus.city/projects/hardware/common/adapters/serial"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
)

type serialPortFactory struct {
	cfact.Factory[parsed.Unit, serial.Serial]

	serialPortCreator serialPortCreator
}

var _ cfact.Factory[parsed.Unit, serial.Serial] = (*serialPortFactory)(nil)

type serialPortCreator interface {
	NewSerial(params PortConfig) (serial.Serial, error)
}

// NewSerialPortFactory creates new factory for serial ports.
// This factory only creates one kind named "serial".
func NewSerialPortFactory() cfact.Factory[parsed.Unit, serial.Serial] {
	return newSerialPortFactoryWithSerialPortCreator(&serialPortCreatorImpl{})
}

func newSerialPortFactoryWithSerialPortCreator(serialPortCreator serialPortCreator) cfact.Factory[parsed.Unit, serial.Serial] {
	sf := &serialPortFactory{
		serialPortCreator: serialPortCreator,
	}

	sf.Factory = cfact.MapFactory[parsed.Unit, serial.Serial]{
		"serial": cfact.MapParams(sf.makeSerial),
	}

	return sf
}

// PortConfig the configuration for serial port.
type PortConfig struct {
	// Device name and path in operating system e.g. /dev/ttyS0.
	// Required.
	PortName string `yaml:"port_name" json:"port_name"`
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
func (p PortConfig) Validate() error {
	return serial.Config{
		PortName:    p.PortName,
		BaudRate:    p.BaudRate,
		DataBits:    p.DataBits,
		StopBits:    p.StopBits,
		ParityMode:  p.ParityMode,
		ReadTimeout: p.ReadTimeout,
	}.Validate()
}

func (f *serialPortFactory) makeSerial(params PortConfig) parsed.Value[parsed.Unit, serial.Serial] {
	return parsed.Ok(
		func(parsed.Unit) (serial.Serial, error) {
			return f.serialPortCreator.NewSerial(params)
		},
	)
}
