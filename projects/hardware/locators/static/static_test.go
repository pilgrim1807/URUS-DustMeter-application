package static

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStaticLocator(t *testing.T) {
	r := require.New(t)

	locator, err := New(Config{
		Latitude:  83.45,
		Longitude: 67.890,
	})
	r.NoError(err)

	l, err := locator.Locate(context.Background())
	r.NoError(err)
	r.Equal(83.45, l.Latitude)
	r.Equal(67.890, l.Longitude)
}
