package static

import (
	"context"

	"urus.city/projects/hardware/sensors/dummy/generators"
)

var _ generators.Generator = (*static)(nil)

type static struct {
	value float64
}

// New ...
func New(cfg Config) (generators.Generator, error) {
	return &static{
		value: cfg.Value,
	}, cfg.Validate()
}

func (s *static) Generate(context.Context) (float64, error) {
	return s.value, nil
}
