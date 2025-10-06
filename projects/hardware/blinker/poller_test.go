package blinker

import (
	"context"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"

	a "urus.city/projects/hardware/blinker/actions"
	btu "urus.city/projects/hardware/blinker/testutils"
)

func TestDriveWithPoller(t *testing.T) {
	r := require.New(t)

	i := 0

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

	err := DriveWithPoller(
		ctx,
		actMap,
		StatusPollerFn(func(ctx context.Context) (testStatus, error) {
			log.Printf("POLLING: %v", time.Now())

			states := []testStatus{
				// NB: step=500, because it's the poll interval

				1,   // on @ t=0; off @ t=500
				2,   // nothing @ t in [500..1000]
				123, // nothing @ t in [1000..1500]
				3,   // on @ t=1500; off @ t=1600 (context cancelled)
			}

			st := states[i%4]

			i++

			return st, nil
		}),
		500*time.Millisecond,
		a.NewActionReceiver(sw, a.WithSleepPrecision(1*time.Millisecond)),
	)
	r.Error(err)
	r.ErrorIs(err, context.Canceled)

	expOnOffSpans := []btu.OnOffSpan{
		{StartMS: 0, EndMS: 500},
		{StartMS: 1500, EndMS: 1600},
	}

	btu.RequireEqualSpans(t, expOnOffSpans, sw.Spans())
}
