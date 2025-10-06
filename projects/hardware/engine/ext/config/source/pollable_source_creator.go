package source

import (
	"errors"

	"urus.city/projects/hardware/engine/ext/config/source/sensor/dummy"
	"urus.city/projects/hardware/engine/ext/source/thermo"
	"urus.city/projects/hardware/engine/source"
	sensor "urus.city/projects/hardware/sensors/gpio"
	"urus.city/projects/hardware/sensors/linux/adc"
	"urus.city/projects/hardware/sensors/linux/battery"
	"urus.city/projects/hardware/sensors/linux/cpu"
	"urus.city/projects/hardware/sensors/linux/disk"
	"urus.city/projects/hardware/sensors/linux/memory"
	"urus.city/projects/hardware/sensors/linux/network"
	hwmontemp "urus.city/projects/hardware/sensors/linux/temperature"
	"urus.city/projects/hardware/sensors/mastech/ms6701"
	"urus.city/projects/hardware/sensors/w1/w1therm"
	"urus.city/projects/hardware/wirenboard/gpio"
)

type pollableSourceCreatorImpl struct{}

var _ pollableSourceCreator = (*pollableSourceCreatorImpl)(nil)

func newPollableSourceCreator() *pollableSourceCreatorImpl {
	return &pollableSourceCreatorImpl{}
}

func (c *pollableSourceCreatorImpl) NewStaticGenerator(params dummy.StaticConfig) (source.PollableSource, error) {
	return dummy.NewStaticGenerator(params)
}

func (c *pollableSourceCreatorImpl) NewRandomGenerator(params dummy.RandomConfig) (source.PollableSource, error) {
	return dummy.NewRandomGenerator(params)
}

func (c *pollableSourceCreatorImpl) NewLinuxCPUSensor(provider cpu.StatsProvider) (source.PollableSource, error) {
	return cpu.New(provider)
}

func (c *pollableSourceCreatorImpl) NewLinuxDiskSensor() (source.PollableSource, error) {
	return disk.New()
}

func (c *pollableSourceCreatorImpl) NewLinuxMemorySensor() (source.PollableSource, error) {
	return memory.New(), nil
}

func (c *pollableSourceCreatorImpl) NewLinuxTemperatureSensor(source string) (source.PollableSource, error) {
	return hwmontemp.New(source), nil
}

func (c *pollableSourceCreatorImpl) NewLinuxBatterySensor(source string) (source.PollableSource, error) {
	return battery.New(source), nil
}

func (c *pollableSourceCreatorImpl) NewLinuxNetworkSensor(iface string) (source.PollableSource, error) {
	return network.New(iface)
}

func (c *pollableSourceCreatorImpl) NewWirenboardADCSensor() (source.PollableSource, error) {
	return nil, errors.New("not implemented")
}

func (c *pollableSourceCreatorImpl) NewMS6701Sensor(cfg ms6701.Config) (source.PollableSource, error) {
	return ms6701.New(cfg)
}

func (c *pollableSourceCreatorImpl) NewGPIOInputSource(input gpio.Input, inverted bool) (source.PollableSource, error) {
	return sensor.New(input, inverted)
}

func (c *pollableSourceCreatorImpl) NewW1ThermometerSensor(source string) (source.PollableSource, error) {
	return w1therm.New(source)
}

func (c *pollableSourceCreatorImpl) NewThermoSource(client thermo.Client) (source.PollableSource, error) {
	return thermo.New(client)
}

func (c *pollableSourceCreatorImpl) NewLinuxADCSensor(name string, channel int) (source.PollableSource, error) {
	return adc.NewADCSensor(name, channel)
}
