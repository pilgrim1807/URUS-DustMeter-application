package source

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"urus.city/projects/hardware/common/adapters/serial"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/cityair/dustmon"
)

type serialSourceFactory struct {
	cfact.Factory[serial.Serial, source.PollableSource]

	serialSourceCreator serialSourceCreator
}

var _ cfact.Factory[serial.Serial, source.PollableSource] = (*serialSourceFactory)(nil)

type serialSourceCreator interface {
	NewDavisVantageProSensor(port serial.Serial) (source.PollableSource, error)
	NewDavisVantagePro2Sensor(port serial.Serial) (source.PollableSource, error)
	NewSimcomA7600eSensor(port serial.Serial) (source.PollableSource, error)
	NewThingenixOneGasSensor(port serial.Serial, ext bool) (source.PollableSource, error)
	NewThingenixFourGasSensor(port serial.Serial, ext bool) (source.PollableSource, error)
	NewThingenixDustSensor(port serial.Serial) (source.PollableSource, error)
	NewThingenixAnemometerSensor(port serial.Serial, decoderVersion int) (source.PollableSource, error)
	NewThingenixGank4Sensor(port serial.Serial) (source.PollableSource, error)
	NewTrolexTX8005Sensor(port serial.Serial, address uint8) (source.PollableSource, error)
	NewStab1251Sensor(port serial.Serial, address uint8) (source.PollableSource, error)
	NewStab4151Sensor(port serial.Serial, address uint8) (source.PollableSource, error)
	NewStab8493Sensor(port serial.Serial, address uint8) (source.PollableSource, error)
	NewCityAirDustSensor(port serial.Serial, mode string) (source.PollableSource, error)
	NewUrusPMSensor(port serial.Serial, address uint8) (source.PollableSource, error)
	NewUrusGasSensor(port serial.Serial, address uint8) (source.PollableSource, error)
	NewEpverXTRA1206NSensor(port serial.Serial, address uint8) (source.PollableSource, error)
}

// NewSerialSourceFactory creates factory for serial driver sources.
// This factory can create following drivers:
//
//	"davis::vantage::pro" - Davis Vantage Pro weather station
//	"davis::vantage::pro2" - Davis Vantage Pro2 weather station
//	"davis::vantage::vue" - Davis Vantage Vue weather station
//	"simcom::a7600e" - Simcom A7600e GSM modem
//	"thingenix::onegas" - Thingenix one gas sensor
//	"thingenix::onegas::old" - Thingenix one gas sensor with old protocol
//	"thingenix::fourgas" - Thingenix gour gas sensor
//	"thingenix::fourgas::old" - Thingenix gour gas sensor with old protocol
//	"thingenix::dust" - Thingenix dust sensor
//	"thingenix::anemometer" - Thingenix anemometer sensor
//	"thingenix::gank4" - Gank4 dust sensor via thingenix adapter
//	"trolex::tx8005" - Trolex TX8005 dust monitor.
//	"stab::1251" - STAB 1251 pH sensor
//	"stab::4151" - STAB 4151 oxygen sensor
//	"stab::8493" - STAB 8393 COD sensor
//	"cityair::dust" - CityAir dust senso
//	"urus::pm" - UrusPM dust sensor
//	"urus::gas" - Urus gas sensor
//	"epver::xtra1206n" - Epver XTRA1206N solar charging controller
func NewSerialSourceFactory() cfact.Factory[serial.Serial, source.PollableSource] {
	return newSerialSourceFactoryWithSourceCreator(
		&serialSourceCreatorImpl{},
	)
}

func newSerialSourceFactoryWithSourceCreator(serialSourceCreator serialSourceCreator) cfact.Factory[serial.Serial, source.PollableSource] {
	sf := &serialSourceFactory{
		serialSourceCreator: serialSourceCreator,
	}

	sf.Factory = cfact.MapFactory[serial.Serial, source.PollableSource]{
		"davis::vantage::pro":     cfact.MapParams(sf.makeDavisVantageProSensor),
		"davis::vantage::pro2":    cfact.MapParams(sf.makeDavisVantagePro2Sensor),
		"davis::vantage::vue":     cfact.MapParams(sf.makeDavisVantagePro2Sensor),
		"simcom::a7600e":          cfact.MapParams(sf.makeSimcomA7600eSensor),
		"thingenix::onegas":       cfact.MapParams(sf.makeThingenixOneGasSensorExt),
		"thingenix::fourgas":      cfact.MapParams(sf.makeThingenixFourGasSensorExt),
		"thingenix::onegas::old":  cfact.MapParams(sf.makeThingenixOneGasSensor),
		"thingenix::fourgas::old": cfact.MapParams(sf.makeThingenixFourGasSensor),
		"thingenix::dust":         cfact.MapParams(sf.makeThingenixDustSensor),
		"thingenix::anemometer":   cfact.MapParams(sf.makeThingenixAnemometerSensor),
		"thingenix::gank4":        cfact.MapParams(sf.makeThingenixGank4Sensor),
		"trolex::tx8005":          cfact.MapParams(sf.makeTrolexTX8005Sensor),
		"stab::1251":              cfact.MapParams(sf.makeStab1251Sensor),
		"stab::4151":              cfact.MapParams(sf.makeStab4151Sensor),
		"stab::8493":              cfact.MapParams(sf.makeStab8493Sensor),
		"cityair::dust":           cfact.MapParams(sf.makeCityAirDustSensor),
		"urus::pm":                cfact.MapParams(sf.makeUrusPMSensor),
		"urus::gas":               cfact.MapParams(sf.makeUrusGasSensor),
		"epver::xtra1206n":        cfact.MapParams(sf.makeEpverXTRA1206NSensor),
	}

	return sf
}

func (f *serialSourceFactory) makeDavisVantageProSensor(noOptions) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewDavisVantageProSensor(port)
		},
	)
}

func (f *serialSourceFactory) makeDavisVantagePro2Sensor(noOptions) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewDavisVantagePro2Sensor(port)
		},
	)
}

func (f *serialSourceFactory) makeSimcomA7600eSensor(noOptions) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewSimcomA7600eSensor(port)
		},
	)
}

func (f *serialSourceFactory) makeThingenixOneGasSensor(noOptions) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewThingenixOneGasSensor(port, false)
		},
	)
}

func (f *serialSourceFactory) makeThingenixFourGasSensor(noOptions) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewThingenixFourGasSensor(port, false)
		},
	)
}

func (f *serialSourceFactory) makeThingenixOneGasSensorExt(noOptions) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewThingenixOneGasSensor(port, true)
		},
	)
}

func (f *serialSourceFactory) makeThingenixFourGasSensorExt(noOptions) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewThingenixFourGasSensor(port, true)
		},
	)
}

func (f *serialSourceFactory) makeThingenixDustSensor(noOptions) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewThingenixDustSensor(port)
		},
	)
}

// AnemometerConfig is the config for the thingenix anemometer sensor.
type AnemometerConfig struct {
	// DecoderVersion sets version of the data decoder.
	// For older devices should be set to 1
	// For newer devices with staus field in data should be set to 2.
	// Optional. If not set then V1 decoder will be used.
	DecoderVersion int `yaml:"decoder_version" json:"decoder_version"`
}

func (c AnemometerConfig) Validate() error {
	return nil
}

func (f *serialSourceFactory) makeThingenixAnemometerSensor(params AnemometerConfig) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewThingenixAnemometerSensor(port, params.DecoderVersion)
		},
	)
}

func (f *serialSourceFactory) makeThingenixGank4Sensor(noOptions) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewThingenixGank4Sensor(port)
		},
	)
}

// ModbusClientConfig is the config for the TrolexTX8005 and STAB modbus sensors.
type ModbusClientConfig struct {
	// ServerID is a device id or address on modbus.
	// Required. Must be set to a value configured on device.
	ServerID uint8 `yaml:"modbus_server_id" json:"modbus_server_id"`
}

// Validate ...
func (p ModbusClientConfig) Validate() error {
	return validation.ValidateStruct(
		&p,
		validation.Field(&p.ServerID, validation.Required),
	)
}

func (f *serialSourceFactory) makeTrolexTX8005Sensor(params ModbusClientConfig) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewTrolexTX8005Sensor(port, params.ServerID)
		},
	)
}

func (f *serialSourceFactory) makeStab1251Sensor(params ModbusClientConfig) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewStab1251Sensor(port, params.ServerID)
		},
	)
}

func (f *serialSourceFactory) makeStab4151Sensor(params ModbusClientConfig) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewStab4151Sensor(port, params.ServerID)
		},
	)
}

func (f *serialSourceFactory) makeStab8493Sensor(params ModbusClientConfig) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewStab8493Sensor(port, params.ServerID)
		},
	)
}

// CityAirDustSensorConfig is the config for the CityAir dust sensor.
type CityAirDustSensorConfig struct {
	// Mode is the data retrieval mode.
	// Can have values:
	// "default" - default mode provides basic measurement params.
	// "extended" - extended mode provides all measurements and extended device data.
	// Optional.
	Mode string `yaml:"mode" json:"mode"`
}

// Validate ...
func (c CityAirDustSensorConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(
			&c.Mode,
			validation.In(dustmon.DataModeDefault, dustmon.DataModeExtended),
		),
	)
}

func (f *serialSourceFactory) makeCityAirDustSensor(params CityAirDustSensorConfig) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewCityAirDustSensor(port, params.Mode)
		},
	)
}

func (f *serialSourceFactory) makeUrusPMSensor(params ModbusClientConfig) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewUrusPMSensor(port, params.ServerID)
		},
	)
}

// GasSensorConfig is the config for the Urus gas sensor.
type GasSensorConfig struct {
	// ServerID is a device id or address on modbus.
	// Required. Must be set to a value configured on device.
	ServerID uint8 `yaml:"modbus_server_id" json:"modbus_server_id"`
}

// Validate ...
func (c GasSensorConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.ServerID, validation.Required),
	)
}

func (f *serialSourceFactory) makeUrusGasSensor(params GasSensorConfig) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewUrusGasSensor(port, params.ServerID)
		},
	)
}

func (f *serialSourceFactory) makeEpverXTRA1206NSensor(params ModbusClientConfig) parsed.Value[serial.Serial, source.PollableSource] {
	return parsed.Ok(
		func(port serial.Serial) (source.PollableSource, error) {
			return f.serialSourceCreator.NewEpverXTRA1206NSensor(port, params.ServerID)
		},
	)
}
