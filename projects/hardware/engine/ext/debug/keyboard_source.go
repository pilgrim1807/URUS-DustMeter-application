package debug

import (
	"bufio"
	"context"
	"os"

	"github.com/pkg/errors"
	"golang.org/x/sync/errgroup"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

type keyboardSource struct {
	out chan data.Values
}

const (
	outDataChannelName = "enter"
	emitValue          = 1.0
)

// NewKeyboardSource returns an active source, which emits a value of 1.0
// to the channel named "enter" each time a "\n" is read from STDIN (happens when
// one presses the enter, basically).
// It panics if Run's context is cancelled. Should be used for debug purposes only.
func NewKeyboardSource() source.RunnableSource {
	return &keyboardSource{
		out: make(chan data.Values),
	}
}

var _ source.Source = (*keyboardSource)(nil)

func (s *keyboardSource) Run(ctx context.Context) error {
	reader := bufio.NewReader(os.Stdin)

	grp, ctx := errgroup.WithContext(ctx)

	grp.Go(func() error {
		for {
			_, err := reader.ReadString('\n')
			if err != nil {
				return errors.Wrapf(err, "failed to read from stdin")
			}

			toEmit := data.Values{outDataChannelName: emitValue}

			select {
			case s.out <- toEmit:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	})

	// There's no easy way to stop the blocking read from Stdin,
	// so instead of trying, we just panic to prevent leaks.
	grp.Go(func() error {
		<-ctx.Done()
		panic("the keyboard debug source is unstoppable!")
	})

	return grp.Wait()
}

func (s *keyboardSource) Out() <-chan data.Values {
	return s.out
}

func (s *keyboardSource) OutputChannels() []schema.Channel {
	return []schema.Channel{outDataChannelName}
}
