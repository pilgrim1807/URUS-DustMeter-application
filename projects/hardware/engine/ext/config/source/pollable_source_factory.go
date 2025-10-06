package source

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/common/adapters/serial"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	ps "urus.city/projects/hardware/engine/ext/config/source/pollable_sources"
	"urus.city/projects/hardware/engine/ext/config/source/sensor/dummy"
	"urus.city/projects/hardware/engine/ext/source/delayed"
	thermoSource "urus.city/projects/hardware/engine/ext/source/thermo"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/benetech/gm1356"
	"urus.city/projects/hardware/sensors/linux/cpu"
	"urus.city/projects/hardware/sensors/mastech/ms6701"
	"urus.city/projects/hardware/wirenboard/gpio"
)

type pollableSourceFactory struct {
	cfact.Factory[parsed.Unit, source.PollableSource]

	serialFact cfact.Factory[serial.Serial, source.PollableSource]

	portmap      map[string]serial.Serial
	gpio         GPIO
	thermometers []string

	pollableSourceCreator pollableSourceCreator
}

var _ cfact.Factory[parsed.Unit, source.PollableSource] = (*pollableSourceFactory)(nil)

type pollableSourceCreator interface {
	NewStaticGenerator(options dummy.StaticConfig) (source.PollableSource, error)
	NewRandomGenerator(options dummy.RandomConfig) (source.PollableSource, error)

	NewLinuxCPUSensor(cpu.StatsProvider) (source.PollableSource, error)
	NewLinuxDiskSensor() (source.PollableSource, error)
	NewLinuxMemorySensor() (source.PollableSource, error)
	NewLinuxNetworkSensor(iface string) (source.PollableSource, error)
	NewLinuxTemperatureSensor(source string) (source.PollableSource, error)
	NewLinuxBatterySensor(source string) (source.PollableSource, error)
	NewLinuxADCSensor(name string, channel int) (source.PollableSource, error)

	NewWirenboardADCSensor() (source.PollableSource, error)
	NewMS6701Sensor(cfg ms6701.Config) (source.PollableSource, error)

	NewGPIOInputSource(input gpio.Input, inverted bool) (source.PollableSource, error)
	NewW1ThermometerSensor(source string) (source.PollableSource, error)
	NewThermoSource(client thermoSource.Client) (source.PollableSource, error)
}

// NewPollableSourceFactory creates factory for pollable sources.
// This factory can create following source kinds:
//
//   - generator::static - generator for fixed values.
//   - generator::random - generator for random values.
//   - linux::memory - source returning memory usage data.
//   - linux::temperature - source returning data from hwmon compatible temperature sensor.
//   - linux::battery - source returning battery status.
//   - linux::cpu - source returning cpu stats.
//   - linux::network - source returning network interface metrics.
//   - linux::disk - source returning disk usage metrics.
//   - serial - source for device driver using serial port.
//   - proxy - device proxy owned device source (if enabled).
//   - gpio::input - source for gpio inputs.
//   - w1::thermometer - source for w1_therm compatible thermometers.
//   - thermo::heater - source for thermo servic.
//   - mastech::ms6701 - source for Mastech MS6701 sound level monitor.
//   - benetech::gm1356 - source for Benetech GM1356 sound level monitor.
func NewPollableSourceFactory(
	portmap map[string]serial.Serial,
	serialFactory cfact.Factory[serial.Serial, source.PollableSource],
	gpio GPIO,
	thermometers []string,
	options ...PollableSourceFactoryOption,
) cfact.Factory[parsed.Unit, source.PollableSource] {
	return newPollableSourceFactoryWithSourceCreator(
		portmap,
		serialFactory,
		gpio,
		thermometers,
		newPollableSourceCreator(),
		options...,
	)
}

func newPollableSourceFactoryWithSourceCreator(
	portmap map[string]serial.Serial,
	serialFactory cfact.Factory[serial.Serial, source.PollableSource],
	gpio GPIO,
	thermometers []string,
	pollableSourceCreator pollableSourceCreator,
	options ...PollableSourceFactoryOption,
) cfact.Factory[parsed.Unit, source.PollableSource] {
	opts := newPollableSourceFactoryOptions(options...)

	sf := &pollableSourceFactory{
		portmap:               portmap,
		serialFact:            serialFactory,
		gpio:                  gpio,
		thermometers:          thermometers,
		pollableSourceCreator: pollableSourceCreator,
		// TODO: add option for ADCInputProvider
	}

	sourcesFacts := map[string]func(yaml.Node) parsed.Value[parsed.Unit, source.PollableSource]{
		"generator::static":  cfact.MapParams(ps.NewStaticGeneratorFactoryFn(sf.pollableSourceCreator.NewStaticGenerator)),
		"generator::random":  cfact.MapParams(sf.makeRandomGegerator),
		"linux::memory":      cfact.MapParams(sf.makeLinuxMemorySensor),
		"linux::temperature": cfact.MapParams(sf.makeLinuxTemperatureSensor),
		"linux::battery":     cfact.MapParams(sf.makeLinuxBatterySensor),
		"linux::network":     cfact.MapParams(sf.makeLinuxNetworkSensor),
		"linux::disk":        cfact.MapParams(sf.makeLinuxDiskSensor),
		"linux::adc":         cfact.MapParams(sf.makeLinuxADCSensor),

		"serial":          cfact.MapParams(sf.makeSerialDevice),
		"gpio::input":     cfact.MapParams(sf.makeGPIOInputSensor),
		"w1::thermometer": cfact.MapParams(sf.makeW1ThermometerSensor),

		"delay":            cfact.MapParams(ps.NewDelayedSourceFactoryFn(sf, delayed.New)),
		"benetech::gm1356": cfact.MapParams(ps.NewGM1356SourceFactoryFn(gm1356.NewDevice, gm1356.New)),
	}

	if opts.deviceProxySourceProvider != nil {
		sourcesFacts["proxy"] = cfact.MapParams(ps.NewDeviceProxySourceFactoryFn(opts.deviceProxySourceProvider))
	}

	if opts.thermoClient != nil {
		sourcesFacts["thermo::heater"] = cfact.MapParams(ps.NewThermoSourceFactoryFn(opts.thermoClient, sf.pollableSourceCreator.NewThermoSource))
	}

	if opts.adcInputProvider != nil {
		sourcesFacts["mastech::ms6701"] = cfact.MapParams(ps.NewMS6701FactoryFn(gpio, opts.adcInputProvider, sf.pollableSourceCreator.NewMS6701Sensor))
	}

	if opts.cpuStatsProvider != nil {
		sourcesFacts["linux::cpu"] = cfact.MapParams(ps.NewLinuxCPUStatsSourceFactoryFn(opts.cpuStatsProvider, sf.pollableSourceCreator.NewLinuxCPUSensor))
	}

	sf.Factory = cfact.MapFactory[parsed.Unit, source.PollableSource](sourcesFacts)

	return sf
}

// SerialSourceConfig is the config for the SerialSource.
type SerialSourceConfig struct {
	// PortName is a name of a configured serial port.
	// Required.
	PortName string `yaml:"port_name" json:"port_name"`
	// Driver is a name of a device driver.
	// Required.
	Driver string `yaml:"driver" json:"driver"`
	// Options is a set of configuration options for a driver.
	// Optional.
	Options yaml.Node `yaml:"options" json:"options"`
}

// Validate ...
func (p SerialSourceConfig) Validate() error {
	return validation.ValidateStruct(
		&p,
		validation.Field(&p.PortName, validation.Required),
		validation.Field(&p.Driver, validation.Required),
	)
}

type noOptions struct{}

// Validate ...
func (p noOptions) Validate() error {
	return nil
}

func (f *pollableSourceFactory) makeSerialDevice(options SerialSourceConfig) parsed.Value[parsed.Unit, source.PollableSource] {
	deviceOptions := f.serialFact.Make(options.Driver, options.Options)
	if deviceOptions.ParseError() != nil {
		return parsed.Err[parsed.Unit, source.PollableSource](deviceOptions.ParseError())
	}

	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {
			port, found := f.portmap[options.PortName]
			if !found {
				return nil, errors.Errorf("port %s not configured", options.PortName)
			}
			return deviceOptions.Build(port)
		},
	)
}

func (f *pollableSourceFactory) makeRandomGegerator(options dummy.RandomConfig) parsed.Value[parsed.Unit, source.PollableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {
			return f.pollableSourceCreator.NewRandomGenerator(options)
		},
	)
}

func (f *pollableSourceFactory) makeLinuxDiskSensor(noOptions) parsed.Value[parsed.Unit, source.PollableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {
			return f.pollableSourceCreator.NewLinuxDiskSensor()
		},
	)
}

func (f *pollableSourceFactory) makeLinuxMemorySensor(noOptions) parsed.Value[parsed.Unit, source.PollableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {
			return f.pollableSourceCreator.NewLinuxMemorySensor()
		},
	)
}

// LinuxTemperatureSourceConfig is the config for the LinuxTemperatureSensor.
type LinuxTemperatureSourceConfig struct {
	// The id of a sensor in sysfs.
	// Optional.
	SensorID int `yaml:"sensor_id" json:"sensor_id"`
}

// Validate ...
func (c LinuxTemperatureSourceConfig) Validate() error {
	return nil
}

func (f *pollableSourceFactory) makeLinuxTemperatureSensor(options LinuxTemperatureSourceConfig) parsed.Value[parsed.Unit, source.PollableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {
			return f.pollableSourceCreator.NewLinuxTemperatureSensor(
				fmt.Sprintf("/sys/class/hwmon/hwmon%d/temp1_input", options.SensorID),
			)
		},
	)
}

// LinuxBatterySourceConfig is the config for the LinuxBatterySensor.
type LinuxBatterySourceConfig struct {
	// BatteryName a name of the battery in the linux sysfs.
	// Required.
	BatteryName string `yaml:"battery_name" json:"battery_name"`
}

// Validate ...
func (c LinuxBatterySourceConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.BatteryName, validation.Required),
	)
}

func (f *pollableSourceFactory) makeLinuxBatterySensor(options LinuxBatterySourceConfig) parsed.Value[parsed.Unit, source.PollableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {
			return f.pollableSourceCreator.NewLinuxBatterySensor(
				fmt.Sprintf("/sys/class/power_supply/%s", options.BatteryName),
			)
		},
	)
}

// LinuxNetworkSensorConfig is the config for the LinuxNetworkSensor.
type LinuxNetworkSensorConfig struct {
	// Interface is the name of a network interface to collect metrics from.
	// Required.
	Interface string `yaml:"interface" json:"interface"`
}

// Validate ...
func (c LinuxNetworkSensorConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Interface, validation.Required),
	)
}

func (f *pollableSourceFactory) makeLinuxNetworkSensor(options LinuxNetworkSensorConfig) parsed.Value[parsed.Unit, source.PollableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {
			return f.pollableSourceCreator.NewLinuxNetworkSensor(options.Interface)
		},
	)
}

func (f *pollableSourceFactory) makeWirenboardADCSensor(noOptions) parsed.Value[parsed.Unit, source.PollableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {
			return f.pollableSourceCreator.NewWirenboardADCSensor()
		},
	)
}

func (f *pollableSourceFactory) makeWirenboardPCBTemperatureSensor(noOptions) parsed.Value[parsed.Unit, source.PollableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {
			return f.pollableSourceCreator.NewWirenboardADCSensor()
		},
	)
}

// GPIOInputConfig is the config for the InputSource.
type GPIOInputConfig struct {
	// InputName is the name of a configured gpio input.
	// Required.
	InputName string `yaml:"input_name" json:"input_name"`
	// Inverted if set to true then output values will be inverted.
	// Optional.
	Inverted bool `yaml:"inverted" json:"inverted"`
}

// Validate ...
func (c GPIOInputConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.InputName, validation.Required),
	)
}

func (f *pollableSourceFactory) makeGPIOInputSensor(options GPIOInputConfig) parsed.Value[parsed.Unit, source.PollableSource] {
	input, err := f.gpio.GetInput(options.InputName)
	if err != nil {
		return parsed.Err[parsed.Unit, source.PollableSource](err)
	}

	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {

			return f.pollableSourceCreator.NewGPIOInputSource(input, options.Inverted)
		},
	)
}

// W1ThermometerConfig is the config for the w1 thermometer source.
type W1ThermometerConfig struct {
	// ID the id of the thermometer to use.
	// Optional.
	ID int `yaml:"id" json:"id"`
}

// Validate ...
func (c W1ThermometerConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(
			&c.ID,
			validation.Min(0),
		),
	)
}

func (f *pollableSourceFactory) makeW1ThermometerSensor(options W1ThermometerConfig) parsed.Value[parsed.Unit, source.PollableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {
			if options.ID > len(f.thermometers)-1 {
				return nil, errors.Errorf("invalid thermometer id: %d", options.ID)
			}
			return f.pollableSourceCreator.NewW1ThermometerSensor(f.thermometers[options.ID])
		},
	)
}

// LinuxADCSensorConfig is the config for the linux adc source.
type LinuxADCSensorConfig struct {
	// Name the name of the iio device in linux sysfs.
	// Required.
	Name string `yaml:"name" json:"name"`
	// Channel a channel number.
	// Optional.
	Channel int `yaml:"channel" json:"channel"`
}

// Validate ...
func (c LinuxADCSensorConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(
			&c.Name,
			validation.Required,
		),
	)
}

func (f *pollableSourceFactory) makeLinuxADCSensor(options LinuxADCSensorConfig) parsed.Value[parsed.Unit, source.PollableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {
			return f.pollableSourceCreator.NewLinuxADCSensor(options.Name, options.Channel)
		},
	)
}
