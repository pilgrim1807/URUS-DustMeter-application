package uuid

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestDefaultUUIDGenerator(t *testing.T) {
	r := require.New(t)

	g := NewDefaultUUIDGenerator()
	id := g.NewV4()
	r.NotNil(id)
	r.NotEqual(uuid.Nil, id)
}
