package sink

import (
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// Condition ...
type Condition interface {
	Check(*data.ImmutableValues) bool
	Channels() []schema.Channel
}

// Heater ...
type Heater interface {
	Switch(on bool) error
	IsEnabled() bool
}
