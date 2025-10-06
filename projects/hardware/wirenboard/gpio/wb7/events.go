//go:build linux

package wb7

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"github.com/warthog618/gpiod"

	"urus.city/projects/hardware/wirenboard/gpio"
)

type eventHandler struct {
	gpio gpio.Provider

	ch     chan int
	offset int
}

// NewEventHandler creates a new event handler.
func NewEventHandler(ctx context.Context, provider gpio.Provider, pin int) (gpio.EventHandler, error) {
	return &eventHandler{
		gpio:   provider,
		offset: pin,
	}, nil
}

// Wait used to wait for a single event from buttons or switches connected to GPIO pins.
// Returns signal level on specified pin as zero or one.
func (h *eventHandler) Wait(ctx context.Context) (int, error) {
	l, err := h.gpio.RequestLine("gpiochip0", h.offset, gpiod.AsInput)
	if err != nil {
		return 0, errors.Wrap(err, "failed to request gpio line")
	}
	defer l.Close()

	lastVal, err := l.Value()
	if err != nil {
		return 0, errors.Wrap(err, "failed to read initial gpio value")
	}

	for {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		default:
			val, err := l.Value()
			if err != nil {
				return 0, errors.Wrap(err, "failed to read gpio value")
			}
			if val != lastVal {
				return val, nil
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
}
