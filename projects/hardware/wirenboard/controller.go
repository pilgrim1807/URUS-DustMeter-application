package wirenboard

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/wirenboard/gpio"
	"urus.city/projects/hardware/wirenboard/gpio/wb6"
	"urus.city/projects/hardware/wirenboard/gpio/wb7"
)

const wbRevisionFilename = "/proc/device-tree/wirenboard/board-revision"

// Revision contains controller hardware revision.
type Revision struct {
	Major int
	Minor int
	Patch int
}

// Controller is an abstraction layer to access hardware specific functionality
// which implemented differently on various wirenboard revisions.
type Controller interface {
	// Revision returns hardware revision.
	Revision() Revision
	// BuzzerPort returns pwm port number of the buzzer.
	BuzzerPort() (int, error)
	// FWButton returns pin number for hardware update button.
	FWButton() (int, error)
	// GPIOEventHandler returns event handler which can be used to monitor changes on GPIO input pins.
	GPIOEventHandler(ctx context.Context, gpio gpio.Provider, pin int) (gpio.EventHandler, error)
}

// ErrUnsupportedRevision ...
var ErrUnsupportedRevision = errors.New("unsupported hardware revision")

type controller struct {
	revision Revision
}

// New creates new controller instance.
// Wirenboard firmware adds its own branch to linux kernel device tree.
// All information about currently running system available under /proc/device-tree/wirenboard.
// Revision of the controller accessible via file `/proc/device-tree/wirenboard/board-revision`.
func New() (Controller, error) {
	return newWithPath(wbRevisionFilename)
}

func newWithPath(path string) (Controller, error) {
	revision, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.Wrap(err, "error reading device tree")
	}

	strParts := strings.Split(
		strings.TrimSpace(
			strings.Trim(string(revision), "\x00"),
		),
		".",
	)

	if len(strParts) != 3 {
		return nil, fmt.Errorf("invalid version number `%s`", revision)
	}

	parts := make([]int, 0, 3)

	for _, part := range strParts {
		p, err := strconv.Atoi(part)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to parse version number")
		}
		parts = append(parts, p)
	}

	return &controller{
		revision: Revision{Major: parts[0],
			Minor: parts[1],
			Patch: parts[2],
		},
	}, nil
}

func (c *controller) Revision() Revision {
	return c.revision
}

func (c *controller) BuzzerPort() (int, error) {
	ports := map[int]int{
		6: WB6PWMBuzzer,
		7: WB7PWMBuzzer,
	}
	return c.getForCurrentRevision(ports)
}

func (c *controller) FWButton() (int, error) {
	pins := map[int]int{
		6: WB6FWButton,
		7: WB7FWButton,
	}
	return c.getForCurrentRevision(pins)
}

func (c *controller) GPIOEventHandler(ctx context.Context, gpio gpio.Provider, pin int) (gpio.EventHandler, error) {
	switch c.revision.Major {
	case 6:
		return wb6.NewEventHandler(ctx, gpio, pin)
	case 7:
		return wb7.NewEventHandler(ctx, gpio, pin)
	default:
		return nil, ErrUnsupportedRevision
	}
}

func (c *controller) getForCurrentRevision(pins map[int]int) (int, error) {
	if port, ok := pins[c.revision.Major]; ok {
		return port, nil
	}

	return 0, ErrUnsupportedRevision
}
