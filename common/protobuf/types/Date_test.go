package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMapUnmapDate(t *testing.T) {
	r := require.New(t)

	sampelPB := &Date{
		Year:  2019,
		Month: 12,
		Day:   13,
	}

	rd, err := UnmapDate(sampelPB)
	r.NoError(err)

	dpb, err := MapDate(rd)
	r.NoError(err)
	r.Equal(sampelPB, dpb)
}
