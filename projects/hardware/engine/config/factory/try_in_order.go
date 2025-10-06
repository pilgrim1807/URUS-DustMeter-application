package factory

import (
	"github.com/samber/lo"
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/engine/config/parsed"
)

type tryInOrder[I, R any] struct {
	facts []Factory[I, R]
}

var _ Factory[any, any] = (*tryInOrder[any, any])(nil)

// TryInOrder constructs a Factory from a list of factories.
// The lookup is implemented like this: try each factory in order, until the first factory
// which has the requested kind in its ListAvailable() is found, and then call Make() on it.
func TryInOrder[I, R any](facts ...Factory[I, R]) Factory[I, R] {
	return &tryInOrder[I, R]{facts: facts}
}

func (f tryInOrder[I, R]) Make(kind string, options yaml.Node) parsed.Value[I, R] {
	for _, fact := range f.facts {
		if IsKindAvaliable(fact, kind) {
			return fact.Make(kind, options)
		}
	}

	return parsed.Err[I, R](
		&UnknownKindError{NotFound: kind, Available: f.ListAvailable()},
	)
}

func (f tryInOrder[I, R]) ListAvailable() []string {
	return lo.FlatMap(f.facts, func(fact Factory[I, R], _ int) []string {
		return fact.ListAvailable()
	})
}
