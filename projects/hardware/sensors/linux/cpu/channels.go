package cpu

import "urus.city/projects/hardware/engine/schema"

// Channels.
const (
	ChannelCores     schema.Channel = "cores"
	ChannelLoadAvg1  schema.Channel = "load_avg_1"
	ChannelLoadAvg5  schema.Channel = "load_avg_5"
	ChannelLoadAvg15 schema.Channel = "load_avg_15"
	ChannelUptime    schema.Channel = "uptime"
)
