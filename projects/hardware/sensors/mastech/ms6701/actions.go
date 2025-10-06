package ms6701

import (
	"context"
	"fmt"
	"strings"

	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/blinker/actions"
)

// BoundAction is a wrapper for actions.Action which
// used to bind together action with an action receiver.
// It's purpose is to be able to run a sequence of actions
// with different action receivers.
type BoundAction interface {
	// Do runs the action against the binded receiver.
	Do(ctx context.Context) error
	// String passed to underlying action.
	String() string
}

type boundAction struct {
	a actions.Action
	r actions.ActionReceiver
}

func (a *boundAction) Do(ctx context.Context) error {
	return a.a.Do(ctx, a.r)
}

func (a *boundAction) String() string {
	return a.a.String()
}

// Bind creates a binded action. Binded action is an action that
// runs against the binded action receiver.
func Bind(a actions.Action, r actions.ActionReceiver) BoundAction {
	return &boundAction{
		a: a,
		r: r,
	}
}

// Sequence will execute the given binded actions in order.
func Sequence(children ...BoundAction) BoundAction {
	return sequenceAction(children)
}

type sequenceAction []BoundAction

func (s sequenceAction) Do(ctx context.Context) error {
	for i, a := range s {
		err := a.Do(ctx)
		if err != nil {
			return errors.Wrapf(err, "action: #%v", i)
		}
	}
	return nil
}

func (s sequenceAction) String() string {
	return fmt.Sprintf("Sequence(%v)", strings.Join(
		lo.Map(s, func(a BoundAction, _ int) string {
			return a.String()
		}),
		"=>",
	))
}

// Repeat will execute the given binded actions n times.
func Repeat(action BoundAction, n int) BoundAction {
	var sequence sequenceAction

	for i := 0; i < n; i++ {
		sequence = append(sequence, action)
	}

	return sequence
}
