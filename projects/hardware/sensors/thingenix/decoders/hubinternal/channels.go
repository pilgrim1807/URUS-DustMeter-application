package hubinternal

import "urus.city/projects/hardware/engine/schema"

// All available channel names
const (
	ChannelBattVoltage schema.Channel = "battVoltage"
	ChannelBattery     schema.Channel = "battery"
	ChannelExtPower    schema.Channel = "extPower"
	ChannelTemperature schema.Channel = "temperature"
	ChannelGX          schema.Channel = "gX"
	ChannelGY          schema.Channel = "gY"
	ChannelGZ          schema.Channel = "gZ"
)
