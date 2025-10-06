package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"

	"urus.city/projects/hardware/common/go/serde"
	"urus.city/projects/hardware/common/go/sync/timers"
	"urus.city/projects/hardware/kv"
	"urus.city/projects/hardware/kv/nsdb"
)

var (
	seqName    = kv.Key("message_id")
	messagesNS = kv.Key("messages")
)

// Queue is a MCSC persistent queue implementation which uses `nsdb.Namespace`
// as a storage. Each queue is supposed to be run in a separate namespace.
//
// A queue won't do anything unless you call `Run()` on it.
//
// NB: The messages must be produced and consumed from the same process!
//
// The general consumption flow is:
//
//  1. the handler is being called with the next available message
//  2. if the handler returns an error, the internal attemp counter is
//     increased, the error is stored, and the messages is retried with a
//     configurable exponential backoff.
//  3. if the handler returns no error, the message is deleted from the queue,
//     the attemp counter and current error are cleared up and we start over.
//
// The production flow is simple: you just `Enqueue()` messages (from multiple
// goroutines, if you want).
type Queue[T any] struct {
	nsdb        *nsdb.Namespace
	seq         kv.Sequence
	serde       serde.SerDe[T]
	handler     Handler[T]
	backoffCalc BackoffCalc

	curAttemptNo int
	curAttempErr error

	noParallelRunsSem *semaphore.Weighted
	lock              *sync.Mutex
	stateChangeCond   *sync.Cond
	cancelErr         error

	timeNow func() time.Time
	logger  log.FieldLogger
}

// Handler is the queue consumer interface. You provide an implementor of it
// on queue construction.
type Handler[T any] interface {
	HandleMessage(context.Context, Message[T]) error
}

// HandlerFn ...
type HandlerFn[T any] func(context.Context, Message[T]) error

// HandleMessage ...
func (hf HandlerFn[T]) HandleMessage(ctx context.Context, msg Message[T]) error {
	return hf(ctx, msg)
}

// Message is the message type. It containt user payload along with some meta
// info.
type Message[T any] struct {
	// ID is assigned to the message when it's being enqueued.
	// It's a monotonically increasing uint64.
	ID MessageID
	// CreatedAt is the time when the message was enqueued.
	CreatedAt time.Time
	// ExpiresAt is the time when message will be deleted from the queue
	// (via TTL).
	ExpiresAt time.Time
	// Payload is user payload.
	Payload T
}

// MessageID ...
type MessageID = uint64

// New creates a new queue.
func New[T any](
	nsdb *nsdb.Namespace,
	serde serde.SerDe[T],
	handler Handler[T],
	options ...Option,
) (*Queue[T], error) {
	opts := newOptions(options...)

	if err := opts.backoffCalc.Validate(); err != nil {
		return nil, errors.Wrapf(err, "invalid backoff params")
	}

	seq, err := nsdb.GetSequence(seqName, 10)
	if err != nil {
		return nil, errors.Wrapf(err, "get sequence")
	}

	lock := &sync.Mutex{}

	return &Queue[T]{
		nsdb:        nsdb,
		seq:         seq,
		serde:       serde,
		handler:     handler,
		backoffCalc: opts.backoffCalc,

		noParallelRunsSem: semaphore.NewWeighted(1),
		lock:              lock,
		stateChangeCond:   sync.NewCond(lock),

		timeNow: opts.timeNowFn,
		logger:  opts.logger,
	}, nil
}

// Run drives all the queue processes. It blocks until either a fatal error is
// encountered or the context is done. It's can't be run multiple times concurrently.
func (q *Queue[T]) Run(ctx context.Context) error {
	if !q.noParallelRunsSem.TryAcquire(1) {
		return fmt.Errorf("can't run the same queue multiple times in parrallel")
	}
	defer q.noParallelRunsSem.Release(1)

	eg, ctx := errgroup.WithContext(ctx)

	eg.Go(func() error {
		return q.mainLoop(ctx)
	})
	eg.Go(func() error {
		<-ctx.Done()
		err := ctx.Err()

		q.stop(err)

		return err
	})

	return eg.Wait()
}

// Enqueue adds a message to the queue with a given TTL.
func (q *Queue[T]) Enqueue(payload T, ttl time.Duration) error {
	// hold the lock all the time
	q.lock.Lock()
	defer q.lock.Unlock()

	now := q.timeNow()
	msg := Message[T]{
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
		Payload:   payload,
	}

	// store the msg
	err := q.createMessage(msg)
	if err != nil {
		return errors.Wrapf(err, "create message")
	}

	// notify the waiting goroutines (NB: still holding the lock)
	q.stateChangeCond.Broadcast()

	return nil
}

func (q *Queue[T]) peek(ctx context.Context) (Message[T], error) {
	// NB: it seems like we're holding the lock all the time
	// but stateChangeCond.Wait() in the loop below releases it
	// until it's notified
	q.lock.Lock()
	defer q.lock.Unlock()

	msg, exists, err := q.getFirstMessage()
	if err != nil {
		return Message[T]{}, err
	}

	for !exists && q.cancelErr == nil {
		// NB: this releases the lock and then acquires it again
		// when notified
		q.stateChangeCond.Wait()

		// check we're not done yet
		if q.cancelErr != nil {
			return Message[T]{}, q.cancelErr
		}

		msg, exists, err = q.getFirstMessage()
		if err != nil {
			return msg, err
		}
	}

	return msg, nil
}

func (q *Queue[T]) mainLoop(ctx context.Context) error {
	for {
		// the context might have been cancelled during the sleep
		// at the end of this loop
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// block until a next message is available
		msg, err := q.peek(ctx)
		if err != nil {
			return errors.Wrapf(err, "peek message")
		}

		// try handling it
		err = q.handler.HandleMessage(ctx, msg)

		// process handler's error
		if err != nil {
			q.logger.
				WithError(err).
				WithFields(log.Fields{
					"message_id": msg.ID,
					"created_at": msg.CreatedAt.Format(time.RFC3339),
					"expires_at": msg.ExpiresAt.Format(time.RFC3339),
					"attempt":    q.curAttemptNo,
				}).Errorf("message handling failed")

			q.curAttempErr = err
			q.curAttemptNo++
			q.backoffSleep(ctx, q.curAttemptNo)
		} else {
			q.curAttempErr = nil
			q.curAttemptNo = 0

			err := q.deleteMessage(msg.ID)
			if err != nil {
				return errors.Wrapf(err, "delete message")
			}
		}
	}
}

func (q *Queue[T]) stop(err error) {
	q.lock.Lock()
	defer q.lock.Unlock()

	q.logger.WithError(err).Info("queue is being stopped")

	q.cancelErr = err
	q.stateChangeCond.Broadcast()
}

func (q *Queue[T]) backoffSleep(ctx context.Context, attempt int) bool {
	return timers.SleepWithContext(ctx, q.backoffCalc.BackoffDuration(attempt))
}
