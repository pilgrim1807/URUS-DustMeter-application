package source

import (
	"context"
	"fmt"

	"github.com/samber/lo"
	"golang.org/x/sync/errgroup"

	"urus.city/projects/hardware/common/go/sync/supervisor"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// Multiplexer combines output of multiple active sources into one output channel.
// Its Run() method controls Run()'s of the inner sources.
// The channel names in the output are prefixed with the origin source's name.
type Multiplexer struct {
	sources map[string]RunnableSource
	out     chan data.Values
}

var _ supervisor.Runnable = (*Multiplexer)(nil)

// NewMultiplexer creates a new Multiplexer from a map of inner sources (name=>RunnableSource).
func NewMultiplexer(sources map[string]RunnableSource) *Multiplexer {
	return &Multiplexer{
		sources: sources,
		out:     make(chan data.Values),
	}
}

// Run implements superviser.Runnable.
// When Run() is called, it runs all the inner sources and starts aggregating their
// output values. It blocks until one of the inner sources' Run() returns, their output
// channel is closed or the context is done.
func (s *Multiplexer) Run(ctx context.Context) error {
	eg, ctx := errgroup.WithContext(ctx)

	for name, src := range s.sources {
		name, src := name, src

		eg.Go(func() error {
			err := src.Run(ctx)
			// NB: wrapping here manually, because premature exit with err==nil
			// is also a reason to stop the whole group and return.
			return fmt.Errorf("inner source '%v' exited: %w", name, err)
		})

		eg.Go(func() error {
			for {
				select {
				case <-ctx.Done():
					return ctx.Err()

				case d, ok := <-src.Out():
					if !ok {
						return fmt.Errorf("inner source '%v' closed out channel", name)
					}

					select {
					case <-ctx.Done():
						return ctx.Err()

					case s.out <- d.PrefixChannels(name):

					}
				}
			}
		})
	}

	err := eg.Wait()

	return err
}

// Out ...
func (s *Multiplexer) Out() <-chan data.Values {
	return s.out
}

// OutputChannels returns a combined list of all inner source channels prefixed
// with the names of the sources. The Group is set to the origin source name.
func (s *Multiplexer) OutputChannels() []schema.ChannelWithSyncGroups {
	return mapFlatMap(s.sources, func(name string, s RunnableSource) []schema.ChannelWithSyncGroups {
		return lo.Map(s.OutputChannels(), func(ch schema.Channel, _ int) schema.ChannelWithSyncGroups {
			return schema.ChannelWithSyncGroups{
				Channel: schema.ChanPath(name, ch),
				Groups:  []schema.SyncGroup{name},
			}
		})
	})
}

func mapFlatMap[K comparable, V any, R any](m map[K]V, f func(k K, v V) []R) []R {
	allVals := []R{}
	for k, v := range m {
		allVals = append(allVals, f(k, v)...)
	}
	return allVals
}
