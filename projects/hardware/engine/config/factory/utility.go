package factory

import (
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/common/yamlconfig"
	"urus.city/projects/hardware/engine/config/parsed"
)

// MapParams returns a function which parses a yaml.Node, validates the result
// and calls the passed function with the parse result if everything went fine.
// It's a helper function to use when constructing factories to avoid duplication
// of parsing and validation logic.
func MapParams[O Validatable, I, R any](
	fn func(O) parsed.Value[I, R],
) func(yaml.Node) parsed.Value[I, R] {
	return func(node yaml.Node) parsed.Value[I, R] {
		opts, err := yamlconfig.DecodeStrict[O](node)
		if err != nil {
			return parsed.Err[I, R](errors.Wrapf(err, "decode failed"))
		}

		if err := opts.Validate(); err != nil {
			return parsed.Err[I, R](errors.Wrapf(err, "validation failed"))
		}

		return fn(opts)
	}
}

// NewEmptyFactory ...
func NewEmptyFactory[I, R any]() Factory[I, R] {
	return MapFactory[I, R]{}
}

// IsKindAvaliable ...
func IsKindAvaliable[I, R any](f Factory[I, R], kind string) bool {
	return lo.Contains(f.ListAvailable(), kind)
}
