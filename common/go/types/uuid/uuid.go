package uuid

import (
	"github.com/google/uuid"
)

// Generator ...
type Generator interface {
	NewV4() uuid.UUID
}
