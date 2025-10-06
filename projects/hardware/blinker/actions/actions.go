package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/samber/lo"
)

// Sequence will execute the given actions in order.
func Sequence(children ...Action) Action {
	return sequenceAction(children)
}

type sequenceAction []Action

func (s sequenceAction) Do(ctx context.Context, ar ActionReceiver) error {
	for i, a := range s {
		err := a.Do(ctx, ar)
		if err != nil {
			return errors.Wrapf(err, "action #%v", i)
		}
	}
	return nil
}

func (s sequenceAction) String() string {
	return fmt.Sprintf("Sequence(%v)", strings.Join(
		lo.Map(s, func(a Action, _ int) string {
			return a.String()
		}),
		"=>",
	))
}

// Loop will execute the given action in an infinite loop.
func Loop(inner Action) Action {
	return &loopAction{inner}
}

type loopAction struct {
	inner Action
}

func (a *loopAction) Do(ctx context.Context, ar ActionReceiver) error {
	for {
		err := a.inner.Do(ctx, ar)
		if err != nil {
			return err
		}
	}
}

func (a *loopAction) String() string {
	return fmt.Sprintf("Loop(%v)", a.inner.String())
}

// SwitchOn turns the switcher on for the given duration. It always tries to
// turn it off after it finishes.
func SwitchOn(dt time.Duration) Action {
	return &switchOnAction{
		dt: dt,
	}
}

type switchOnAction struct {
	dt time.Duration
}

func (a *switchOnAction) Do(ctx context.Context, ar ActionReceiver) error {
	return ar.SwitchOn(ctx, a.dt)
}

func (a *switchOnAction) String() string {
	return fmt.Sprintf("SwitchOn(%v)", a.dt)
}

// Sleep pauses the execution for the given duration.
func Sleep(dt time.Duration) Action {
	return &sleepAction{
		dt: dt,
	}
}

// SwitchOff turns the switcherr of for the given duration. It always tries to
// turn it on after it finishes.
func SwitchOff(dt time.Duration) Action {
	return &switchOffAction{
		dt: dt,
	}
}

type switchOffAction struct {
	dt time.Duration
}

func (a *switchOffAction) Do(ctx context.Context, ar ActionReceiver) error {
	return ar.SwitchOff(ctx, a.dt)
}

func (a *switchOffAction) String() string {
	return fmt.Sprintf("SwitchOff(%v)", a.dt)
}

type sleepAction struct {
	dt time.Duration
}

func (a *sleepAction) Do(ctx context.Context, ar ActionReceiver) error {
	return ar.Sleep(ctx, a.dt)
}

func (a *sleepAction) String() string {
	return fmt.Sprintf("Sleep(%v)", a.dt)
}
