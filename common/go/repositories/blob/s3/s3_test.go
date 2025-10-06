package s3

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPublicURL(t *testing.T) {
	r := require.New(t)

	s := &s3{
		publicURLPrefix: "test-prefix",
	}

	u, err := s.GetPublicURL(context.Background(), "/test/path")
	r.NoError(err)
	r.Equal("test-prefix/test/path", u)
}
