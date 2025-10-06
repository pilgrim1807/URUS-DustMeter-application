package source

import (
	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/cityair/dustmon"
	"urus.city/projects/hardware/sensors/davis/vantage"
	"urus.city/projects/hardware/sensors/epver/xtra1206n"
	"urus.city/projects/hardware/sensors/modbus"
	a7600e "urus.city/projects/hardware/sensors/simcom/a7600e"
	"urus.city/projects/hardware/sensors/stab/stab1251"
	"urus.city/projects/hardware/sensors/stab/stab4151"
	"urus.city/projects/hardware/sensors/stab/stab8493"
	"urus.city/projects/hardware/sensors/thingenix/anemometer"
	"urus.city/projects/hardware/sensors/thingenix/dust"
	"urus.city/projects/hardware/sensors/thingenix/fourgas"
	"urus.city/projects/hardware/sensors/thingenix/gank4"
	"urus.city/projects/hardware/sensors/thingenix/onegas"
	"urus.city/projects/hardware/sensors/trolex/tx8005"
	"urus.city/projects/hardware/sensors/urus/urusgas"
	"urus.city/projects/hardware/sensors/urus/uruspm"
)

type serialSourceCreatorImpl struct {
	serial serial.Serial
}

var _ serialSourceCreator = (*serialSourceCreatorImpl)(nil)

func (c *serialSourceCreatorImpl) NewDavisVantageProSensor(port serial.Serial) (source.PollableSource, error) {
	return vantage.New(port, vantage.NewLoopPacketDecoder(), vantage.LoopCommand)
}

func (c *serialSourceCreatorImpl) NewDavisVantagePro2Sensor(port serial.Serial) (source.PollableSource, error) {
	return vantage.New(port, vantage.NewLoop2PacketDecoder(), vantage.LPSCommand)
}

func (c *serialSourceCreatorImpl) NewSimcomA7600eSensor(port serial.Serial) (source.PollableSource, error) {
	return a7600e.New(port)
}

func (c *serialSourceCreatorImpl) NewThingenixOneGasSensor(port serial.Serial, ext bool) (source.PollableSource, error) {
	return onegas.New(port, ext)
}

func (c *serialSourceCreatorImpl) NewThingenixFourGasSensor(port serial.Serial, ext bool) (source.PollableSource, error) {
	return fourgas.New(port, ext)
}

func (c *serialSourceCreatorImpl) NewThingenixDustSensor(port serial.Serial) (source.PollableSource, error) {
	return dust.New(port)
}

func (c *serialSourceCreatorImpl) NewThingenixAnemometerSensor(port serial.Serial, decoderVersion int) (source.PollableSource, error) {
	return anemometer.New(port, decoderVersion)
}

func (c *serialSourceCreatorImpl) NewThingenixGank4Sensor(port serial.Serial) (source.PollableSource, error) {
	return gank4.New(port)
}

func (c *serialSourceCreatorImpl) NewTrolexTX8005Sensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	return tx8005.New(
		address,
		modbus.NewRTUClient(port),
	)
}

func (c *serialSourceCreatorImpl) NewStab1251Sensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	return stab1251.New(address, modbus.NewRTUClient(port))
}

func (c *serialSourceCreatorImpl) NewStab4151Sensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	return stab4151.New(address, modbus.NewRTUClient(port))
}

func (c *serialSourceCreatorImpl) NewStab8493Sensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	return stab8493.New(address, modbus.NewRTUClient(port))
}

func (c *serialSourceCreatorImpl) NewCityAirDustSensor(port serial.Serial, mode string) (source.PollableSource, error) {
	return dustmon.New(dustmon.Config{
		Port: port,
		Mode: mode,
	})
}

func (c *serialSourceCreatorImpl) NewUrusPMSensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	return uruspm.New(
		address,
		modbus.NewRTUClient(port),
	)
}

func (c *serialSourceCreatorImpl) NewUrusGasSensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	return urusgas.New(
		address,
		modbus.NewRTUClient(port),
	)
}

func (c *serialSourceCreatorImpl) NewEpverXTRA1206NSensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	return xtra1206n.New(
		address,
		modbus.NewRTUClient(port),
	)
}
