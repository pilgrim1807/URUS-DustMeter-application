package db

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/kv/tsdb"
)

func TestDBSink(t *testing.T) {
	tsdbM := &tsdbMock{}
	defer tsdbM.AssertExpectations(t)

	sink := New(tsdbM, 155*time.Millisecond)

	d := data.Data{
		TimestampMS: 11,
		Values: data.Values{
			"a": 1,
		},
	}.ToImmutable()
	bulk := bulkFromData(d, 155*time.Millisecond)

	tsdbM.On("InsertBulk", bulk).Return(nil)

	sink.Process(context.Background(), d)
}

func TestBulkFromData(t *testing.T) {
	r := require.New(t)

	res := bulkFromData(
		data.Data{
			TimestampMS: 11,
			Values: data.Values{
				"a": 1,
				"b": 3,
			},
		}.ToImmutable(),
		147*time.Millisecond,
	)

	exp := []tsdb.BulkItem[float64]{
		{
			Metric: "a",
			Reading: tsdb.Reading[float64]{
				TimestampMS: 11,
				Value:       1,
			},
			TTL: 147 * time.Millisecond,
		},
		{
			Metric: "b",
			Reading: tsdb.Reading[float64]{
				TimestampMS: 11,
				Value:       3,
			},
			TTL: 147 * time.Millisecond,
		},
	}

	r.ElementsMatch(exp, res)
}

type tsdbMock struct {
	mock.Mock
}

var _ TSDBWriter[float64] = (*tsdbMock)(nil)

func (m *tsdbMock) InsertBulk(items []tsdb.BulkItem[float64]) error {
	args := m.Called(items)
	return args.Error(0)
}
