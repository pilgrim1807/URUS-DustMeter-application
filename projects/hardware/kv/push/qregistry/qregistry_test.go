package qregistry

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/serde"
	"urus.city/projects/hardware/kv/nsdb"
	"urus.city/projects/hardware/kv/queue"
	"urus.city/projects/hardware/kv/testutils/tmpdb"
)

func TestRegistry(t *testing.T) {
	r := require.New(t)

	db, cleanup, err := tmpdb.New()
	defer cleanup()
	r.NoError(err)

	ndb, err := nsdb.New(db)
	r.NoError(err)

	root := ndb.Namespace([]byte("root_ns"))

	reg := New[string](root, &serde.String{})

	coll1 := &collector{}
	q1, err := reg.AddQueue("q1", coll1)
	r.NoError(err)

	// no duplicate names
	_, err = reg.AddQueue("q1", coll1)
	r.Error(err)
	r.ErrorContains(err, "queue 'q1' already exists")

	coll2 := &collector{}
	q2, err := reg.AddQueue("q2", coll2)
	r.NoError(err)

	err = q1.Enqueue("msg1-1", 10*time.Second)
	r.NoError(err)
	err = q1.Enqueue("msg1-2", 10*time.Second)
	r.NoError(err)
	err = q2.Enqueue("msg2-1", 10*time.Second)
	r.NoError(err)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	r.NoError(reg.LogStats())

	err = reg.Run(ctx)
	r.ErrorIs(err, context.DeadlineExceeded)

	r.Equal([]string{"msg1-1", "msg1-2"}, coll1.messages)
	r.Equal([]string{"msg2-1"}, coll2.messages)
}

type collector struct {
	messages []string
}

func (c *collector) HandleMessage(_ context.Context, msg queue.Message[string]) error {
	c.messages = append(c.messages, msg.Payload)

	return nil
}
