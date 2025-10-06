package pollable_sources

import (
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/ext/config/source/sensor/dummy"
	"urus.city/projects/hardware/engine/source"
)

// NewStaticGeneratorFactoryFn creates factory function for dummy.StaticGenerator pollable source.
func NewStaticGeneratorFactoryFn(creatorFn func(params dummy.StaticConfig) (source.PollableSource, error)) FactoryFn[dummy.StaticConfig, parsed.Unit, source.PollableSource] {
	return func(options dummy.StaticConfig) parsed.Value[parsed.Unit, source.PollableSource] {
		return parsed.Ok(
			func(parsed.Unit) (source.PollableSource, error) {
				return creatorFn(options)
			},
		)
	}
}
