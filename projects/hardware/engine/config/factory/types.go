package factory

import (
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/engine/config/parsed"
)

// Factory defines a factory of "parseable" objects.
// It knows how to create object of a particular type given a name and options.
// The returned values is wrapped with parsed.Value to facilitate separation
// of the parsing step and the actual construction step.
type Factory[I, R any] interface {
	Make(string, yaml.Node) parsed.Value[I, R]
	ListAvailable() []string
}

// Validatable is a thing that can be validated. Used by MapParams().
type Validatable interface {
	Validate() error
}
