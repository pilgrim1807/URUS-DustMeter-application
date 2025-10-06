package random

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRandomGenerator(t *testing.T) {
	r := require.New(t)

	s, err := New(Config{
		Multiplier: 2,
	})
	r.NoError(err)

	v1, err := s.Generate(context.Background())
	r.NoError(err)

	v2, err := s.Generate(context.Background())
	r.NoError(err)

	r.NotEqual(v1, v2)
}
