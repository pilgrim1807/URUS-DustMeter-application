package serializers

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/kv/tsdb"
)

func TestDefault(t *testing.T) {
	r := require.New(t)

	ser := &DefaultSerializer{}

	res, err := ser.SerializeJSON([]tsdb.Reading[float64]{
		{TimestampMS: 1, Value: 11.1},
		{TimestampMS: 2, Value: 22.2},
	})
	r.NoError(err)
	r.JSONEq(`{"readings": [[1, 11.1], [2, 22.2]]}`, string(res))
}
