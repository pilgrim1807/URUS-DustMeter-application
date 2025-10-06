package static

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStaticGenerator(t *testing.T) {
	r := require.New(t)

	s, err := New(Config{
		Value: 123.33,
	})
	r.NoError(err)

	v, err := s.Generate(context.Background())
	r.NoError(err)
	r.Equal(123.33, v)
}
