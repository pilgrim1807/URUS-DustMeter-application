package dustmon

import "urus.city/projects/hardware/engine/schema"

// All available channels for CityAir dust sensor.
const (
	ChannelDeviceUptime                 schema.Channel = "device_uptime"
	ChannelMainSensorUptime             schema.Channel = "main_sensor_uptime"
	ChannelReserveSensorUptime          schema.Channel = "reserve_sensor_uptime"
	ChannelVoltage                      schema.Channel = "voltage"
	ChannelMainSensorCurrent            schema.Channel = "main_sensor_current"
	ChannelReserveSensorCurrent         schema.Channel = "reserve_sensor_current"
	ChannelHeaterCurrent                schema.Channel = "heater_current"
	ChannelPM1Primary                   schema.Channel = "pm1_primary"
	ChannelPM1Reserve                   schema.Channel = "pm1_reserve"
	ChannelPM25Primary                  schema.Channel = "pm2.5_primary"
	ChannelPM25Reserve                  schema.Channel = "pm2.5_reserve"
	ChannelPM10Primary                  schema.Channel = "pm10_primary"
	ChannelPM10Reserve                  schema.Channel = "pm10_reserve"
	ChannelPMTotalPrimary               schema.Channel = "pm_total_primary"
	ChannelPMTotalReserve               schema.Channel = "pm_total_reserve"
	ChannelSensorTemperature0           schema.Channel = "sensor_temp0"
	ChannelSensorTemperature1           schema.Channel = "sensor_temp1"
	ChannelSensorTemperature2           schema.Channel = "sensor_temp2"
	ChannelSensorTemperature3           schema.Channel = "sensor_temp3"
	ChannelSensorTemperature4           schema.Channel = "sensor_temp4"
	ChannelCPUTemperature               schema.Channel = "cpu_temp"
	ChannelTemperatureErrorFlagsPrimary schema.Channel = "temp_err_flags_primary"
	ChannelTemperatureErrorFlagsReserve schema.Channel = "temp_err_flags_reserve"
	ChannelFanErrorFlags                schema.Channel = "fan_err_flags"
	ChannelHeaterFlags                  schema.Channel = "heater_flags"
)
