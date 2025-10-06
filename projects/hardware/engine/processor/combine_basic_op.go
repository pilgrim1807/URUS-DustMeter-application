package processor

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// CombineBasicOp is a CombineOp implementation for declarative definition
// of combine operations.
type CombineBasicOp struct {
	CombineFn func(*data.ImmutableValues) (*data.ImmutableValues, error)

	OpInputChannels  []schema.Channel
	OpOutputChannels []schema.Channel
	OpHashableParams hashable.Hashable
	OpName           string
}

var _ CombineOp = (*CombineBasicOp)(nil)

// Combine ...
func (op *CombineBasicOp) Combine(vals *data.ImmutableValues) (*data.ImmutableValues, error) {
	return op.CombineFn(vals)
}

// InputChannels ...
func (op *CombineBasicOp) InputChannels() []string {
	return op.OpInputChannels
}

// OutputChannels ...
func (op *CombineBasicOp) OutputChannels() []string {
	return op.OpOutputChannels
}

// Name ...
func (op *CombineBasicOp) Name() string {
	return op.OpName
}

// HashableParams ...
func (op *CombineBasicOp) HashableParams() hashable.Hashable {
	if op.OpHashableParams == nil {
		return hashable.Unit()
	}

	return op.OpHashableParams
}

// Validate ...
func (op *CombineBasicOp) Validate() error {
	return validation.ValidateStruct(op,
		validation.Field(&op.OpInputChannels, validation.Required),
		validation.Field(&op.OpOutputChannels, validation.Required),
		validation.Field(&op.CombineFn, validation.Required),
		validation.Field(&op.OpName, validation.Required),
	)
}
