package factory

import (
	"github.com/samber/lo"
	"golang.org/x/exp/slices"
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/engine/config/parsed"
)

// MapFactory is a simple implementation of Factory.
// The name speaks for itself.
type MapFactory[I, R any] map[string]func(yaml.Node) parsed.Value[I, R]

var _ Factory[any, any] = (MapFactory[any, any])(nil)

// Make ...
func (mf MapFactory[I, R]) Make(kind string, options yaml.Node) parsed.Value[I, R] {
	maker, found := mf[kind]
	if !found {
		return parsed.Err[I, R](
			&UnknownKindError{NotFound: kind, Available: mf.ListAvailable()},
		)
	}

	return maker(options)
}

// ListAvailable ...
func (mf MapFactory[I, R]) ListAvailable() []string {
	keys := lo.Keys(mf)
	slices.Sort(keys)
	return keys
}
