package actions

import (
	"context"
	"time"
)

// Forever is a shortcut for max possible duration.
const Forever = time.Duration(1<<63 - 1)

// Action represents an action decription. It allows you to treat actions
// like data and construct elegant action sequences.
// This package implements all the actions needed to control a simple switch.
type Action interface {
	Do(context.Context, ActionReceiver) error
	String() string
}

// ActionReceiver is an object all actions are supposed to be run against
// (by passing it to Action::Do()).
type ActionReceiver interface {
	SwitchOn(context.Context, time.Duration) error
	SwitchOff(context.Context, time.Duration) error
	Sleep(context.Context, time.Duration) error
}

// Switcher represents a thing which can be turned on or off.
type Switcher interface {
	Switch(on bool) error
}
