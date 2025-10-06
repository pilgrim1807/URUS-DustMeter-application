package serial

import (
	"urus.city/projects/hardware/common/adapters/serial"
)

type serialPortCreatorImpl struct{}

var _ serialPortCreator = (*serialPortCreatorImpl)(nil)

func (c *serialPortCreatorImpl) NewSerial(params PortConfig) (serial.Serial, error) {
	return serial.New(serial.Config{
		PortName:    params.PortName,
		BaudRate:    params.BaudRate,
		DataBits:    params.DataBits,
		StopBits:    params.StopBits,
		ParityMode:  params.ParityMode,
		ReadTimeout: params.ReadTimeout,
	})
}
