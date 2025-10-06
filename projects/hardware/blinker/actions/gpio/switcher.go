package gpio

import "github.com/pkg/errors"

// Switcher performs switchingo on/off on a GPIO output port.
type Switcher struct {
	gpioOutput Output
}

// NewSwitcher creates a new GPIO switcher.
func NewSwitcher(gpioOutput Output) *Switcher {
	return &Switcher{
		gpioOutput: gpioOutput,
	}
}

// Switch implements actions.Switcher. It just writes the passed value to the
// underlying GPIO output pin.
func (sw *Switcher) Switch(on bool) error {
	err := sw.gpioOutput.Write(on)
	if err != nil {
		return errors.Wrapf(err, "GPIO write")
	}

	return nil
}
