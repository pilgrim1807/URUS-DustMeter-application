package types

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestMapUnmapUUID(t *testing.T) {
	r := require.New(t)

	sample := uuid.New()

	upb := MapUUID(sample)
	ru, err := UnmapUUID(upb)
	r.NoError(err)
	r.Equal(sample.String(), ru.String())
}
