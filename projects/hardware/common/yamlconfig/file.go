package yamlconfig

import (
	"github.com/pkg/errors"
	"github.com/samber/lo"
)

// Validatable ...
type Validatable interface {
	Validate() error
}

// FromYAMLFile creates new config from yaml file and validates it.
func FromYAMLFile[T Validatable](filename string) (T, error) {
	res, err := NewIdentityParser[T]().ParseYAMLFromFile(filename)
	if err != nil {
		return lo.Empty[T](), errors.Wrap(err, "parse")
	}

	err = res.Validate()
	if err != nil {
		return lo.Empty[T](), errors.Wrap(err, "validate")
	}

	return res, nil
}
