package sensor

import "urus.city/projects/hardware/engine/schema"

// All available channel names
const (
	ChannelRSSICSQ schema.Channel = "rssi_csq"
	ChannelRSSIDBM schema.Channel = "rssi_dbm"
	ChannelBer     schema.Channel = "ber"
)
