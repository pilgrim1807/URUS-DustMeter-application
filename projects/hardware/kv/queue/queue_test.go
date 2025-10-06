package queue

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"urus.city/projects/hardware/common/go/serde"
	"urus.city/projects/hardware/kv/nsdb"
	"urus.city/projects/hardware/kv/testutils/tmpdb"
)

func TestQueue(t *testing.T) {
	// this test caught some race conditions before they were fixed
	// useful to run with --runs_per_test=500

	t.Run("general flow (has messages before Run)", func(t *testing.T) {
		r := require.New(t)

		ns := mkNSDB(t)
		startTime, timeNow, setTime := mkTimeMachine()

		coll := newCollector(0)
		q := mkQueue(t, ns, coll, timeNow, nil)

		// TIME WARP
		setTime(startTime.Add(1 * time.Second))

		// we already have 1 message before start
		err := q.Enqueue("msg1", 1*time.Second)
		r.NoError(err)

		eg, _ := errgroup.WithContext(context.Background())

		eg.Go(func() error {
			runQueue(t, q, 3*time.Second)
			return nil
		})

		eg.Go(func() error {
			// sleep to make sure Run() goroutine has started
			time.Sleep(1 * time.Second)

			// enqueue one more message from a parallel goroutine
			err := q.Enqueue("msg2", 2*time.Second)
			r.NoError(err)
			return nil
		})

		err = eg.Wait()
		r.NoError(err)
		r.Equal(
			[]Message[string]{
				{
					ID:        1,
					CreatedAt: startTime.Add(1 * time.Second),
					ExpiresAt: startTime.Add(2 * time.Second),
					Payload:   "msg1",
				},
				{
					ID:        2,
					CreatedAt: startTime.Add(1 * time.Second),
					ExpiresAt: startTime.Add(3 * time.Second),
					Payload:   "msg2",
				},
			},
			coll.Messages(),
		)

		// ensure if we run it for the second time, there's no messages
		coll = newCollector(0)
		q = mkQueue(t, ns, coll, timeNow, nil)

		runQueue(t, q, 1*time.Second)
		r.Empty(coll.Messages())
	})

	t.Run("general flow (no messages before Run)", func(t *testing.T) {
		r := require.New(t)

		ns := mkNSDB(t)
		startTime, timeNow, setTime := mkTimeMachine()

		coll := newCollector(0)
		q := mkQueue(t, ns, coll, timeNow, nil)

		// TIME WARP
		setTime(startTime.Add(1 * time.Second))

		eg, _ := errgroup.WithContext(context.Background())

		eg.Go(func() error {
			runQueue(t, q, 3*time.Second)
			return nil
		})

		eg.Go(func() error {
			// sleep to make sure Run() goroutine has started
			time.Sleep(1 * time.Second)

			// enqueue a message from a parallel goroutine
			err := q.Enqueue("msg1", 2*time.Second)
			r.NoError(err)
			return nil
		})

		err := eg.Wait()
		r.NoError(err)
		r.Equal(
			[]Message[string]{
				{
					ID:        1,
					CreatedAt: startTime.Add(1 * time.Second),
					ExpiresAt: startTime.Add(3 * time.Second),
					Payload:   "msg1",
				},
			},
			coll.Messages(),
		)
	})
}

func TestQueueErrorHandling(t *testing.T) {
	t.Run("general retry flow", func(t *testing.T) {
		r := require.New(t)

		ns := mkNSDB(t)
		startTime, timeNow, setTime := mkTimeMachine()
		startTimeRaw := time.Now()

		coll := newCollector(2)
		q := mkQueue(t, ns, coll, timeNow, &BackoffCalc{
			InitialBackoff:        200 * time.Millisecond,
			NextBackoffMultiplier: 2.0,
			MaxBackoff:            1 * time.Second,
		})

		// TIME WARP
		setTime(startTime.Add(1 * time.Second))

		// this will be rejected 2 times and accepted on the 3rd time
		err := q.Enqueue("msg1", 20*time.Second)
		r.NoError(err)

		err = q.Enqueue("msg2", 30*time.Second)
		r.NoError(err)

		runQueue(t, q, 1*time.Second)

		requireEqualAttempts(r,
			[]attemptedMessage[string]{
				// 0 attempt - fail
				{
					ReceivedAt: startTimeRaw,
					Message: Message[string]{
						ID:        1,
						CreatedAt: startTime.Add(1 * time.Second),
						ExpiresAt: startTime.Add(21 * time.Second),
						Payload:   "msg1",
					},
				},
				// 1 attempt (backoff(1) = 200ms) - fail
				{
					ReceivedAt: startTimeRaw.Add(200 * time.Millisecond),
					Message: Message[string]{
						ID:        1,
						CreatedAt: startTime.Add(1 * time.Second),
						ExpiresAt: startTime.Add(21 * time.Second),
						Payload:   "msg1",
					},
				},
				// 2 attempt (backoff(2) = 400ms) - ok
				{
					ReceivedAt: startTimeRaw.Add((200 + 400) * time.Millisecond),
					Message: Message[string]{
						ID:        1,
						CreatedAt: startTime.Add(1 * time.Second),
						ExpiresAt: startTime.Add(21 * time.Second),
						Payload:   "msg1",
					},
				},
				// another message right after the prev attemp - ok
				{
					ReceivedAt: startTimeRaw.Add((200 + 400) * time.Millisecond),
					Message: Message[string]{
						ID:        2,
						CreatedAt: startTime.Add(1 * time.Second),
						ExpiresAt: startTime.Add(31 * time.Second),
						Payload:   "msg2",
					},
				},
			},
			coll.AttemptedMessages,
			50*time.Millisecond,
		)
	})

	t.Run("ensure messages not deleted on failures", func(t *testing.T) {
		// the storage is the same between runs
		ns := mkNSDB(t)

		startTimeRaw := time.Now()
		startTime, timeNow, setTime := mkTimeMachine()

		// repeat 3 times:
		// - create a queue
		// - enqueue a message that will fail
		// - check attemp the message we equeued in the first run
		//	 (in the 2nd and 3rd runs we should see the same message attemped)
		//
		// so in each run we enqueue an additional message, but we try to process
		// the one from the first run (because it always fails)
		for i := 0; i < 3; i++ {
			t.Run(fmt.Sprintf("run:%v", i), func(t *testing.T) {
				r := require.New(t)

				coll := newCollector(2)
				q := mkQueue(t, ns, coll, timeNow, &BackoffCalc{
					InitialBackoff:        500 * time.Millisecond,
					NextBackoffMultiplier: 2.0,
					MaxBackoff:            1 * time.Second,
				})

				// TIME WARP
				setTime(startTime.Add(1 * time.Second))

				// this will be rejected
				err := q.Enqueue("msg1", 20*time.Second)
				r.NoError(err)

				runQueue(t, q, 100*time.Millisecond)

				requireEqualAttempts(r,
					[]attemptedMessage[string]{
						// 0 attempt - fail
						{
							// each run's duration is 100ms (context timeout)
							// so make a correction to the expected recaived at time
							ReceivedAt: startTimeRaw.Add(time.Duration(i*100) * time.Millisecond),
							Message: Message[string]{
								ID:        1,
								CreatedAt: startTime.Add(1 * time.Second),
								ExpiresAt: startTime.Add(21 * time.Second),
								Payload:   "msg1",
							},
						},
					},
					coll.AttemptedMessages,
					50*time.Millisecond,
				)
			})
		}
	})
}

func TestQueueParallelRunPrevention(t *testing.T) {
	r := require.New(t)

	ns := mkNSDB(t)
	startTime, timeNow, setTime := mkTimeMachine()

	coll := newCollector(0)
	q := mkQueue(t, ns, coll, timeNow, nil)

	// TIME WARP
	setTime(startTime.Add(1 * time.Second))

	eg, _ := errgroup.WithContext(context.Background())

	// try running the queue from multiple goroutines simultaneously
	eg.Go(func() error {
		runQueue(t, q, 1*time.Second)
		return nil
	})

	// let the first run start, and run it for the second time
	time.Sleep(100 * time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	err := q.Run(ctx)
	r.Error(err)
	r.ErrorContains(err, "can't run the same queue multiple times in parrallel")

	err = eg.Wait()
	r.NoError(err)
}

func TestQueueStats(t *testing.T) {
	r := require.New(t)

	ns := mkNSDB(t)
	startTime, timeNow, setTime := mkTimeMachine()

	coll := newCollector(10)
	q := mkQueue(t, ns, coll, timeNow, &BackoffCalc{
		InitialBackoff:        200 * time.Millisecond,
		NextBackoffMultiplier: 2.0,
		MaxBackoff:            1 * time.Second,
	})

	// TIME WARP
	setTime(startTime.Add(1 * time.Second))

	stats, err := q.GetStats()
	r.NoError(err)
	r.Equal(
		Stats{},
		stats,
	)

	err = q.Enqueue("msg1", 15*time.Second)
	r.NoError(err)

	stats, err = q.GetStats()
	r.NoError(err)
	r.Equal(
		Stats{
			NumMessages: 1,
			Head: MessageInfo{
				CreatedAt: startTime.Add(1 * time.Second),
				ExpiresAt: startTime.Add(1 * time.Second).Add(15 * time.Second),
			},
			Tail: MessageInfo{
				CreatedAt: startTime.Add(1 * time.Second),
				ExpiresAt: startTime.Add(1 * time.Second).Add(15 * time.Second),
			},
		},
		stats,
	)

	// TIME WARP
	setTime(startTime.Add(2 * time.Second))

	err = q.Enqueue("msg2", 25*time.Second)
	r.NoError(err)

	stats, err = q.GetStats()
	r.NoError(err)
	r.Equal(
		Stats{
			NumMessages: 2,
			Head: MessageInfo{
				CreatedAt: startTime.Add(1 * time.Second),
				ExpiresAt: startTime.Add(1 * time.Second).Add(15 * time.Second),
			},
			Tail: MessageInfo{
				CreatedAt: startTime.Add(2 * time.Second),
				ExpiresAt: startTime.Add(2 * time.Second).Add(25 * time.Second),
			},
		},
		stats,
	)

	runQueue(t, q, 1*time.Second)

	stats, err = q.GetStats()
	r.NoError(err)
	r.Equal(
		Stats{
			NumMessages:    2,
			CurAttempt:     3,
			PrevAttemptErr: fmt.Errorf("handler failed (3)"),
			Head: MessageInfo{
				CreatedAt: startTime.Add(1 * time.Second),
				ExpiresAt: startTime.Add(1 * time.Second).Add(15 * time.Second),
			},
			Tail: MessageInfo{
				CreatedAt: startTime.Add(2 * time.Second),
				ExpiresAt: startTime.Add(2 * time.Second).Add(25 * time.Second),
			},
		},
		stats,
	)
}

func requireEqualAttempts(
	r *require.Assertions,
	expAttempts []attemptedMessage[string],
	actualAttempts []attemptedMessage[string],
	delta time.Duration,
) {
	r.Equal(
		len(expAttempts),
		len(actualAttempts),
		"number of runs differ; exp = %+v; act = %+v",
		expAttempts,
		actualAttempts,
	)

	for i := range expAttempts {
		expAttempt := expAttempts[i]
		actAttempt := actualAttempts[i]

		r.Equal(expAttempt.Message, actAttempt.Message, "attempt message differs")

		r.InDelta(
			expAttempt.ReceivedAt.UnixMilli(),
			actAttempt.ReceivedAt.UnixMilli(),
			float64(delta.Milliseconds()),
			"attempt #%v ReceivedAt time differs: %v vs %v",
			i,
			expAttempt.ReceivedAt.Format(time.StampMilli),
			actAttempt.ReceivedAt.Format(time.StampMilli),
		)

	}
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

func mkQueue(
	t *testing.T,
	db *nsdb.Namespace,
	h Handler[string],
	timeNow func() time.Time,
	backoffCalc *BackoffCalc,
) *Queue[string] {
	r := require.New(t)

	if backoffCalc == nil {
		backoffCalc = &BackoffCalc{
			InitialBackoff:        1 * time.Second,
			NextBackoffMultiplier: 2.0,
			MaxBackoff:            3 * time.Second,
		}
	}

	q, err := New[string](
		db,
		&serde.String{},
		h,
		WithTimeNowFn(timeNow),
		WithBackoffCalc(*backoffCalc),
	)
	r.NoError(err)

	return q
}

func mkTimeMachine() (time.Time, func() time.Time, func(time.Time)) {
	lock := sync.Mutex{}
	curTime := time.Now().UTC().Truncate(1 * time.Second)

	timeNow := func() time.Time {
		lock.Lock()
		defer lock.Unlock()

		return curTime
	}

	setTime := func(tm time.Time) {
		lock.Lock()
		defer lock.Unlock()

		curTime = tm
	}

	return curTime, timeNow, setTime
}

func newCollector(failAttempts int) *collector[string] {
	return &collector[string]{
		failAttempts: failAttempts,
	}
}

type collector[T any] struct {
	failAttempts int
	curAttempt   int

	AttemptedMessages []attemptedMessage[T]
}

type attemptedMessage[T any] struct {
	Message    Message[T]
	ReceivedAt time.Time
}

// HandleMessage implements Handler
func (c *collector[T]) HandleMessage(_ context.Context, msg Message[T]) error {
	c.AttemptedMessages = append(c.AttemptedMessages, attemptedMessage[T]{
		Message:    msg,
		ReceivedAt: time.Now(),
	})

	c.curAttempt++

	if c.curAttempt <= c.failAttempts {
		return fmt.Errorf("handler failed (%v)", c.curAttempt)
	}

	return nil
}

func (c *collector[T]) Messages() []Message[T] {
	return lo.Map(c.AttemptedMessages, func(m attemptedMessage[T], _ int) Message[T] {
		return m.Message
	})
}

func runQueue[T any](t *testing.T, q *Queue[T], timeout time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	err := q.Run(ctx)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

var _ Handler[string] = (*collector[string])(nil)
