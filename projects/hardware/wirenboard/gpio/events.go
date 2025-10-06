package gpio

import "context"

// EventHandler used to wait for events on gpio pins.
// This interface requires linux kernel version 5.10 or later.
type EventHandler interface {
	Wait(context.Context) (int, error)
}
