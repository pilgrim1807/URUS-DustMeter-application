package factory

import (
	"github.com/samber/lo"
	"golang.org/x/exp/slices"

	"urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
)

// Factory defines a factory of "parseable" objects.
// It knows how to create object of a particular type given a name and options.
// The returned values is wrapped with parsed.Value to facilitate separation
// of the parsing step and the actual construction step.
type Factory[O, I, R any] interface {
	Make(string, O) parsed.Value[I, R]
	ListAvailable() []string
}

// MapFactory is a simple implementation of Factory.
type MapFactory[O, I, R any] map[string]func(O) parsed.Value[I, R]

var _ Factory[any, any, any] = (MapFactory[any, any, any])(nil)

// Make ...
func (mf MapFactory[O, I, R]) Make(kind string, options O) parsed.Value[I, R] {
	maker, found := mf[kind]
	if !found {
		return parsed.Err[I, R](
			&factory.UnknownKindError{NotFound: kind, Available: mf.ListAvailable()},
		)
	}

	return maker(options)
}

// ListAvailable ...
func (mf MapFactory[O, I, R]) ListAvailable() []string {
	keys := lo.Keys(mf)
	slices.Sort(keys)
	return keys
}
