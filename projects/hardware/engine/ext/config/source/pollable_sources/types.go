package pollable_sources

import (
	"urus.city/projects/hardware/engine/config/parsed"
)

// FactoryFn is a factory function used by actual factory to create different kinds.
// It is intended to be used when creating different factories for same kinds of entities.
type FactoryFn[O, I, R any] func(O) parsed.Value[I, R]
