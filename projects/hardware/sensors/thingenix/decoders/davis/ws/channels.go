package ws

import "urus.city/projects/hardware/engine/schema"

// All available channel names
const (
	ChannelPressure_Pa             schema.Channel = "pressure_Pa"
	ChannelIndoorTemperature       schema.Channel = "indoorTemperature"
	ChannelIndoorHumidity          schema.Channel = "indoorHumidity"
	ChannelTemperature             schema.Channel = "temperature"
	ChannelHumidity                schema.Channel = "humidity"
	ChannelWindDirection           schema.Channel = "windDirection"
	ChannelWindSpeed               schema.Channel = "windSpeed"
	ChannelAvg10min_windSpeed      schema.Channel = "avg10min_windSpeed"
	ChannelAvg2min_windSpeed       schema.Channel = "avg2min_windSpeed"
	ChannelGust10min_windSpeed     schema.Channel = "gust10min_windSpeed"
	ChannelGust10min_windDirection schema.Channel = "gust10min_windDirection"
	ChannelRainRate_mmh            schema.Channel = "rainRate_mmh"
)
