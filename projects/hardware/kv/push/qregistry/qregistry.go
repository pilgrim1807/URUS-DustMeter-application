package qregistry

import (
	"context"
	"fmt"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	log "github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"

	"urus.city/projects/hardware/common/go/serde"
	"urus.city/projects/hardware/kv/nsdb"
	"urus.city/projects/hardware/kv/queue"
)

// Registry is a collection of named queues with the same value type.
// It ensures that each queue has a unique name, and that name is
// then used to create individual per-queue namespaces.
//
// It's supposed to be used in a builder-like fashion: you pass it to someone
// who makes calls to `AddQueue` on it (in our case it would be the
// main controller config parser), and when that someone is done with adding
// queues, you can `Run()` on it and it starts driving all the queues.
type Registry[T any] struct {
	rootDB *nsdb.Namespace
	serDe  serde.SerDe[T]

	queues []queueBinding[T]

	logger log.FieldLogger
}

type queueBinding[T any] struct {
	Name  string
	Queue *queue.Queue[T]
}

// New constructs a new `Registry`.
func New[T any](rootDB *nsdb.Namespace, serDe serde.SerDe[T]) *Registry[T] {
	return &Registry[T]{
		rootDB: rootDB,
		serDe:  serDe,
		logger: log.WithFields(log.Fields{
			"sys": "qregistry",
		}),
	}
}

// AddQueue add a queue to the collection.
// The queue is created on top of the root DB namespaced with the given name.
//
// NB: not a thread-safe method:
//   - don't call concurrently
//   - no more calls to `AddQueue()` after calling `Run()`
func (r *Registry[T]) AddQueue(name string, handler queue.Handler[T]) (*queue.Queue[T], error) {
	_, exists := lo.Find(r.queues, func(qb queueBinding[T]) bool {
		return qb.Name == name
	})
	if exists {
		return nil, fmt.Errorf("queue '%v' already exists", name)
	}

	namespacedDB := r.rootDB.Namespace([]byte(name))

	newQ, err := queue.New(
		namespacedDB,
		r.serDe,
		handler,
		queue.WithLogger(r.logger.WithFields(log.Fields{
			"sys":   "queue",
			"queue": name,
		})),
	)
	if err != nil {
		return nil, fmt.Errorf("new queue")
	}

	r.queues = append(r.queues, queueBinding[T]{
		Name:  name,
		Queue: newQ,
	})

	return newQ, nil
}

// Run drives all queues in the collection.
// Must be called only after the adding is done. No more calls to `AddQueue()`
// after calling `Run()`.
func (r *Registry[T]) Run(ctx context.Context) error {
	grp, ctx := errgroup.WithContext(ctx)

	for _, qb := range r.queues {
		qb := qb
		grp.Go(func() error {
			r.logger.WithField("queue", qb.Name).Info("running queue")

			err := qb.Queue.Run(ctx)

			return errors.Wrapf(err, "run queue '%v'", qb.Name)
		})
	}

	return grp.Wait()
}

// LogStats logs each queue's stats.
func (r *Registry[T]) LogStats() error {
	for _, qb := range r.queues {
		stats, err := qb.Queue.GetStats()
		if err != nil {
			return errors.Wrapf(err, "get stats for queue '%v'", qb.Name)
		}

		r.logger.
			WithFields(log.Fields{"queue": qb.Name}).
			Infof("stats: %v", stats)
	}

	return nil
}
