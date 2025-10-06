package yamlconfig

import (
	"github.com/samber/lo"
	"gopkg.in/yaml.v3"
)

// DecodeStrict decodes a YAML node allowing only known fields.
func DecodeStrict[T any](node yaml.Node) (T, error) {
	var res T

	node.KnownFields(true)

	if err := node.Decode(&res); err != nil {
		return lo.Empty[T](), err
	}

	return res, nil
}
