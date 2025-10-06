//go:build linux

package gpio

import (
	"sync"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"github.com/warthog618/gpiod"
)

type io struct {
	gpio Provider

	chip   string
	offset int

	mux sync.Mutex
}

var _ IO = (*io)(nil)

// NewIO creates a new gpio input/output.
func NewIO(chip string, offset int) IO {
	return newIOWithProvider(
		NewProvider(),
		chip,
		offset,
	)
}

func newIOWithProvider(prov Provider, chip string, offset int) IO {
	return &io{
		gpio:   prov,
		chip:   chip,
		offset: offset,
	}
}

// Read reads the current state of the gpio input.
func (i *io) Read() (bool, error) {
	i.mux.Lock()
	defer i.mux.Unlock()

	line, err := i.gpio.RequestLine(i.chip, i.offset, gpiod.AsInput)
	if err != nil {
		return false, errors.Wrapf(err, "failed to request gpio line %d on chip %s", i.offset, i.chip)
	}
	defer func() {
		err := line.Close()
		if err != nil {
			log.Errorf("failed to close gpio line %d on chip %s: %s", i.offset, i.chip, err)
		}
	}()

	val, err := line.Value()
	if err != nil {
		return false, errors.Wrapf(err, "failed to get value from gpio line %d on chip %s", i.offset, i.chip)
	}

	if val == 0 {
		return false, nil
	}

	return true, nil
}

// Write sets the state of the gpio output.
func (i *io) Write(state bool) error {
	i.mux.Lock()
	defer i.mux.Unlock()

	val := 0
	if state {
		val = 1
	}

	line, err := i.gpio.RequestLine(i.chip, i.offset, gpiod.AsOutput(val))
	if err != nil {
		return errors.Wrapf(err, "failed to request gpioline %d on %s", i.offset, i.chip)
	}
	return errors.Wrapf(line.Close(), "failed to close gpioline %d on %s", i.offset, i.chip)
}
