package uuid

import "github.com/google/uuid"

// DefaultUUIDGenerator implements UUIDv4 generation
type DefaultUUIDGenerator struct{}

// NewDefaultUUIDGenerator ...
func NewDefaultUUIDGenerator() *DefaultUUIDGenerator {
	return &DefaultUUIDGenerator{}
}

// NewV4 ...
func (dg *DefaultUUIDGenerator) NewV4() uuid.UUID {
	return uuid.New()
}
