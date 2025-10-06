package uuid

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestStubUUIDGenerator(t *testing.T) {
	r := require.New(t)

	id := uuid.New()
	g := NewStubUUIDGenerator(id)

	generatedID := g.NewV4()
	r.Equal(id, generatedID)
}
