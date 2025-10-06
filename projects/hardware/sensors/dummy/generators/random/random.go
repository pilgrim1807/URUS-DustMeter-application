package random

import (
	"context"
	"math/rand"
	"time"

	"urus.city/projects/hardware/sensors/dummy/generators"
)

var _ generators.Generator = (*random)(nil)

type random struct {
	rand       *rand.Rand
	multiplier float64
}

// New ...
func New(cfg Config) (generators.Generator, error) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return &random{
		rand:       r,
		multiplier: cfg.Multiplier,
	}, cfg.Validate()
}

func (s *random) Generate(context.Context) (float64, error) {
	return s.rand.Float64() * s.multiplier, nil
}
