//go:build linux

package wb6

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
	"github.com/warthog618/gpiod"

	"urus.city/projects/hardware/wirenboard/gpio"
)

type eventHandler struct {
	gpio    gpio.Provider
	handler gpiod.EventHandler

	ch     chan int
	chip   string
	offset int
}

// NewEventHandler creates a new event handler.
func NewEventHandler(ctx context.Context, provider gpio.Provider, pin int) (EventHandler, error) {
	ch := make(chan int)
	handler := newHandler(ctx, ch)
	return newWithHandler(provider, pin, ch, handler)
}

func newWithHandler(provider gpio.Provider, pin int, ch chan int, handler gpiod.EventHandler) (EventHandler, error) {
	// this magic came from the wirenbord manual.
	chip := pin / 32
	offset := pin % 32

	return &eventHandler{
		gpio:    provider,
		chip:    fmt.Sprintf("gpiochip%d", chip),
		offset:  offset,
		ch:      ch,
		handler: handler,
	}, nil
}

// Wait used to wait for a single event from buttons or switches connected to GPIO pins.
// Returns signal level on specified pin as zero or one.
func (h *eventHandler) Wait(ctx context.Context) (int, error) {
	l, err := h.gpio.RequestLine(
		h.chip,
		h.offset,
		gpiod.WithPullUp,
		gpiod.WithBothEdges,
		gpiod.WithEventHandler(h.handler),
		gpiod.WithDebounce(10*time.Millisecond))
	if err != nil {
		return 0, errors.Wrap(err, "failed to request gpio line")
	}
	defer l.Close()

	select {
	case val := <-h.ch:
		return val, nil
	case <-ctx.Done():
		return 0, errors.Wrap(ctx.Err(), "wait for gpio event canceled by context")
	}
}

func newHandler(ctx context.Context, ch chan<- int) gpiod.EventHandler {
	return func(evt gpiod.LineEvent) {
		val := 0
		if evt.Type == gpiod.LineEventRisingEdge {
			val = 1
		}
		select {
		case ch <- val:
		default:
		}
	}
}
