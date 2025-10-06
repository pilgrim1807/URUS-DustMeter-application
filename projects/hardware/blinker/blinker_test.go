package blinker

import (
	"context"
	"fmt"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	a "urus.city/projects/hardware/blinker/actions"
	btu "urus.city/projects/hardware/blinker/testutils"
)

func TestBlinker(t *testing.T) {
	r := require.New(t)

	actMap := map[testStatus]a.Action{
		1: a.SwitchOn(a.Forever),
		2: a.Sleep(a.Forever),
		3: a.Sequence(
			a.SwitchOn(500*time.Millisecond),
			a.Sleep(500*time.Millisecond),
		),
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(1600*time.Millisecond, cancel)

	sw := btu.NewSwitch(t)

	bl := New(
		a.NewActionReceiver(sw, a.WithSleepPrecision(1*time.Millisecond)),
		actMap,
	)

	eg, ctx := errgroup.WithContext(ctx)

	eg.Go(func() error {
		return bl.Run(ctx)
	})

	eg.Go(func() error {
		log.Printf("PUSHING STATUS: %v", time.Now())

		states := []testStatus{
			// NB: step=500, because it's the poll interval

			1,   // on @ t=0; off @ t=500
			2,   // nothing @ t in [500..1000]
			123, // nothing @ t in [1000..1500]
			3,   // on @ t=1500; off @ t=1600 (context cancelled)
		}

		for _, st := range states {
			err := bl.HandleNewStatus(ctx, st)
			r.NoError(err)
			time.Sleep(500 * time.Millisecond)
		}

		return nil
	})

	err := eg.Wait()
	r.Error(err)
	r.ErrorIs(err, context.Canceled)

	expOnOffSpans := []btu.OnOffSpan{
		{StartMS: 0, EndMS: 500},
		{StartMS: 1500, EndMS: 1600},
	}

	btu.RequireEqualSpans(t, expOnOffSpans, sw.Spans())
}

type testStatus int

func (s testStatus) Equal(other testStatus) bool {
	return s == other
}

func (s testStatus) String() string {
	return fmt.Sprintf("{testStatus=%v}", int(s))
}
