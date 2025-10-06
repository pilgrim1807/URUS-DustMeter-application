package uuid

import (
	"github.com/google/uuid"
)

// StubUUIDGenerator allows to define generator with static UUID value
type StubUUIDGenerator struct {
	stub uuid.UUID
}

// NewStubUUIDGenerator ...
func NewStubUUIDGenerator(stub uuid.UUID) *StubUUIDGenerator {
	return &StubUUIDGenerator{
		stub: stub,
	}
}

// NewStubUUIDGeneratorFromString ...
func NewStubUUIDGeneratorFromString(s string) (*StubUUIDGenerator, error) {
	stub, err := uuid.Parse(s)
	if err != nil {
		return nil, err
	}
	return &StubUUIDGenerator{
		stub: stub,
	}, nil
}

// MustNewStubUUIDGeneratorFromString ...
func MustNewStubUUIDGeneratorFromString(s string) *StubUUIDGenerator {
	sg, err := NewStubUUIDGeneratorFromString(s)
	if err != nil {
		panic(err)
	}
	return sg
}

// NewV4 ...
func (mg *StubUUIDGenerator) NewV4() uuid.UUID {
	return mg.stub
}
