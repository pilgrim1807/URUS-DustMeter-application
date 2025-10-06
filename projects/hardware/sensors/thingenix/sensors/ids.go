package sensors

// SensorID the thingenix designated id for sensors.
type SensorID uint16

const (
	// HubInternal - internal hub sensors.
	HubInternal SensorID = 0x0001
	// FourGas four gas sensor.
	FourGas SensorID = 0x0006
	// OneGas one gas sensor.
	OneGas SensorID = 0x0013
	// FourGasExtended four gas sensor with extended protocol.
	FourGasExtended SensorID = 0x0094
	// OneGasExtended one gas sensor with extended protocol.
	OneGasExtended SensorID = 0x0095
	// AnemometerSensor anememeter sensor.
	AnemometerSensor SensorID = 0x0014
	// Dust sensor.
	Dust SensorID = 0x0021
	// FourGasExtendedV2 four gas sensor with extended protocol using V2 data format.
	FourGasExtendedV2 SensorID = 0x0091
	// Gank4 dust monitor.
	Gank4Dust SensorID = 0x0092
	// TrolexAirXD - Thingenix's adapter for Trolex AirXD.
	TrolexAirXD SensorID = 0x0097
	// DavisWS - Thingenix's adapter for Davis Weather Station.
	DavisWS SensorID = 0x0098
)
