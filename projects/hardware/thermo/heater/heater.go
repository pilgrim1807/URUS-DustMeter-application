package heater

import (
	"sync"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/wirenboard/gpio"
)

// Heater is used to control a heater switch connected to a
// GPIO output and track it state.
type Heater struct {
	state      bool
	gpioOutput gpio.Output

	mux sync.Mutex
}

// New creates new heater.
func New(output gpio.Output, initialState bool) (*Heater, error) {
	h := &Heater{
		gpioOutput: output,
	}

	err := h.Switch(initialState)
	if err != nil {
		return nil, errors.Wrap(err, "set heater initial state")
	}

	return h, nil
}

// Switch switches the state of a heater.
func (h *Heater) Switch(on bool) error {
	h.mux.Lock()
	defer h.mux.Unlock()

	err := h.gpioOutput.Write(on)
	if err != nil {
		return errors.Wrap(err, "switch heater")
	}

	h.state = on

	return nil
}

// IsEnabled return the last set state of the heater.
func (h *Heater) IsEnabled() bool {
	h.mux.Lock()
	defer h.mux.Unlock()

	return h.state
}
