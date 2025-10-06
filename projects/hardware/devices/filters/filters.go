package filters

import (
	"urus.city/projects/hardware/engine/data"
)

// ValueFilter used to filter out invalid values from devices
type ValueFilter interface {
	Process(input data.Values) (good data.Values, bad data.Values)
}
