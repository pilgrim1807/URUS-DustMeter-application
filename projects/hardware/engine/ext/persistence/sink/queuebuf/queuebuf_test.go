package queuebuf

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
	dserde "urus.city/projects/hardware/engine/data/serde"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/kv/nsdb"
	"urus.city/projects/hardware/kv/queue"
	"urus.city/projects/hardware/kv/testutils/tmpdb"
)

func TestQueueBuffer(t *testing.T) {
	r := require.New(t)

	ndb := mkNSDB(t)

	testSink := &testSink{}

	q, sink, err := New[*queue.Queue[Data]](
		testSink,
		1000*time.Millisecond,
		QueueProviderFn[*queue.Queue[Data]](
			func(qh queue.Handler[Data]) (*queue.Queue[Data], error) {
				return queue.New[Data](
					ndb.Namespace([]byte("qqq")),
					&dserde.ImmutableDataProtobuf{},
					qh,
				)
			},
		),
	)
	r.NoError(err)

	err = sink.Process(context.Background(), data.Data{
		TimestampMS: 13,
		Values: data.Values{
			"a": 123,
		},
	}.ToImmutable())
	r.NoError(err)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	err = q.Run(ctx)
	r.ErrorIs(err, context.DeadlineExceeded)

	r.Equal(
		[]data.Data{
			{
				TimestampMS: 13,
				Values: data.Values{
					"a": 123,
				},
			},
		},
		testSink.collected,
	)
}

func TestQueueBufferTTL(t *testing.T) {
	r := require.New(t)

	ndb := mkNSDB(t)

	testSink := &testSink{}

	q, sink, err := New[*queue.Queue[Data]](
		testSink,
		1000*time.Millisecond,
		QueueProviderFn[*queue.Queue[Data]](
			func(qh queue.Handler[Data]) (*queue.Queue[Data], error) {
				return queue.New[Data](
					ndb.Namespace([]byte("qqq")),
					&dserde.ImmutableDataProtobuf{},
					qh,
				)
			},
		),
	)
	r.NoError(err)
	r.NoError(sink.CheckSchema([]schema.ChannelWithSyncGroups{
		{Channel: "stuff"},
	}))

	err = sink.Process(context.Background(), data.Data{
		TimestampMS: 13,
		Values: data.Values{
			"a": 123,
		},
	}.ToImmutable())
	r.NoError(err)

	qstats, err := q.GetStats()
	r.NoError(err)
	r.Equal(1, qstats.NumMessages)

	time.Sleep(1 * time.Second)

	qstats, err = q.GetStats()
	r.NoError(err)
	r.Equal(0, qstats.NumMessages)
}

func TestQueueBufferCheckInnerSchema(t *testing.T) {
	r := require.New(t)

	ndb := mkNSDB(t)

	testSink := &testSink{}

	_, sink, err := New[*queue.Queue[Data]](
		testSink,
		1000*time.Millisecond,
		QueueProviderFn[*queue.Queue[Data]](
			func(qh queue.Handler[Data]) (*queue.Queue[Data], error) {
				return queue.New[Data](
					ndb.Namespace([]byte("qqq")),
					&dserde.ImmutableDataProtobuf{},
					qh,
				)
			},
		),
	)
	r.NoError(err)

	checkSchemaErr := sink.CheckSchema([]schema.ChannelWithSyncGroups{
		{Channel: "bad"},
	})
	r.Error(checkSchemaErr)
	r.ErrorContains(checkSchemaErr, "inner check error")
}

func mkNSDB(t *testing.T) *nsdb.Namespace {
	r := require.New(t)

	kvdb, cleanup, err := tmpdb.New()
	t.Cleanup(func() { cleanup() })
	r.NoError(err)

	ndb, err := nsdb.New(kvdb)
	r.NoError(err)

	return ndb.Namespace([]byte("testns"))
}

type testSink struct {
	collected []data.Data
}

var _ processor.Sink = (*testSink)(nil)

func (s *testSink) CheckSchema(inputSchema []schema.ChannelWithSyncGroups) (err error) {
	if len(inputSchema) == 1 && inputSchema[0].Channel == "bad" {
		return fmt.Errorf("inner check error")
	}

	return nil
}

func (s *testSink) Process(_ context.Context, d *data.ImmutableData) error {
	s.collected = append(s.collected, d.ToMutable())
	return nil
}
