package vantage

import "urus.city/projects/hardware/engine/schema"

// All available channel names
const (
	ChannelBarometer              schema.Channel = "barometer"
	ChannelInsideTemp             schema.Channel = "inside_temp"
	ChannelInsideHumidity         schema.Channel = "inside_humidity"
	ChannelOutsideTemp            schema.Channel = "outside_temp"
	ChannelOutsideHumidity        schema.Channel = "outside_humidity"
	ChannelWindDirection          schema.Channel = "wind_direction"
	ChannelWindSpeed              schema.Channel = "wind_speed"
	ChannelAvgWindSpeed2min       schema.Channel = "avg_wind_speed_2min"
	ChannelAvgWindSpeed10min      schema.Channel = "avg_wind_speed_10min"
	ChannelWindGust10min          schema.Channel = "wind_gust_10min"
	ChannelWindGustDirection10min schema.Channel = "wind_gust_direction_10min"
	ChannelRainRate               schema.Channel = "rain_rate"
)
