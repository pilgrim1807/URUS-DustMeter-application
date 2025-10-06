package queuebuf

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/kv/queue"
)

// New returns a sink, which will buffer messages in a queue before sending it
// to an inner sink.
// It takes a sink and a "queue provider". A provider is needed here, because
// we can register the queue consumer only at the very moment a queue is
// created.
//
// `ttl` specifies what TTL will be assigned to each message when it's put into
// a queue.
//
// Returns a new queue and a buffering sink.
//
// The returned sink delegates schema checking to `innerSink`.
func New[Q Queue](
	innerSink processor.Sink,
	ttl time.Duration,
	qProvider QueueProvider[Q],
) (Q, processor.Sink, error) {
	qh := &queueHandler{
		sink: innerSink,
	}

	q, err := qProvider.NewQueue(qh)
	if err != nil {
		return lo.Empty[Q](), nil, errors.Wrapf(err, "new queue")
	}

	snk := &sink[Q]{
		q:     q,
		ttl:   ttl,
		inner: innerSink,
	}

	return q, snk, nil
}

// Data is a convenience alias to make the code more compact.
type Data = *data.ImmutableData

// Queue is the enqueueing part of a queue interface. The buffering sink only
// needs this much to use a queue.
type Queue interface {
	Enqueue(d Data, ttl time.Duration) error
}

// QueueProvider is a queue provider/factory. Used by `New` to construct a
// queue and pass a handler to it.
type QueueProvider[Q Queue] interface {
	NewQueue(queue.Handler[Data]) (Q, error)
}

// QueueProviderFn ...
type QueueProviderFn[Q any] func(queue.Handler[Data]) (Q, error)

// NewQueue ...
func (pf QueueProviderFn[Q]) NewQueue(qh queue.Handler[Data]) (Q, error) {
	return pf(qh)
}

type sink[Q Queue] struct {
	q     Queue
	ttl   time.Duration
	inner processor.Sink
}

var _ processor.Sink = (*sink[Queue])(nil)

// CheckSchema implements processor.Sink.
func (s *sink[Q]) CheckSchema(inputSchema []schema.ChannelWithSyncGroups) (err error) {
	return s.inner.CheckSchema(inputSchema)
}

// Process implements processor.Sink.
func (s *sink[Q]) Process(_ context.Context, d *data.ImmutableData) error {
	err := s.q.Enqueue(d, s.ttl)
	return errors.Wrapf(err, "enqueue message")
}

type queueHandler struct {
	sink processor.Sink
}

var _ queue.Handler[Data] = (*queueHandler)(nil)

// HandleMessage implements queue.Handler.
func (h *queueHandler) HandleMessage(ctx context.Context, msg queue.Message[Data]) error {
	err := h.sink.Process(ctx, msg.Payload)
	return errors.Wrapf(err, "inner sink process")
}
