package config

import (
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/common/go/errctx"
)

// ErrorContext is the error context attached via errctx to errors occurring
// during the parse and build phases.
type ErrorContext struct {
	ShortDescription string
	Node             yaml.Node
}

// AddErrorContext returns a function adding an ErrorContext to an error.
// Useful when mapping parsed.Value's errors.
func AddErrorContext(ec *ErrorContext) func(err error) error {
	return func(err error) error {
		return errctx.AddContext(err, ec)
	}
}

// AddErrorContextFromNode returns a function which constructs an ErrorContext
// from a YAML node and adds it to an error.
// Useful when mapping parsed.Value's errors.
func AddErrorContextFromNode(shortDescr string, node yaml.Node) func(err error) error {
	return AddErrorContext(ErrorContextFromNode(shortDescr, node))
}

// ErrorContextFromNode constructs an ErrorContext from a YAML node.
func ErrorContextFromNode(shortDescr string, node yaml.Node) *ErrorContext {
	return &ErrorContext{
		ShortDescription: shortDescr,
		Node:             node,
	}
}
