package memory

import "urus.city/projects/hardware/engine/schema"

// All available channel names
const (
	ChannelActive     schema.Channel = "active"
	ChannelAvailable  schema.Channel = "available"
	ChannelBuffers    schema.Channel = "buffers"
	ChannelCached     schema.Channel = "cached"
	ChannelFree       schema.Channel = "free"
	ChannelInactive   schema.Channel = "inactive"
	ChannelSwapCached schema.Channel = "swap_cached"
	ChannelSwapFree   schema.Channel = "swap_free"
	ChannelSwapTotal  schema.Channel = "swap_total"
	ChannelTotal      schema.Channel = "total"
	ChannelUsed       schema.Channel = "used"
)
