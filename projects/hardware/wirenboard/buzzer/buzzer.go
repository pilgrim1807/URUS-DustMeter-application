package buzzer

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/errors"
)

// Buzzer used to control wirenboard's buzzer
type Buzzer interface {
	Buzz(freq int, duration time.Duration) error
}

type buzzer struct {
	port    int32
	sysfs   sysfs
	rootDev string
	pwmDev  string
}

// New creates a new buzzer
func New(dev string, port int32) Buzzer {
	return newWithSysfs(newSysfs(), dev, port)
}

func newWithSysfs(sysfs sysfs, dev string, port int32) Buzzer {
	return &buzzer{
		sysfs:   sysfs,
		rootDev: dev,
		port:    port,
		pwmDev:  fmt.Sprintf("pwm%d", port),
	}
}

// Buzz plays a sound using onboard buzzer
func (b *buzzer) Buzz(freq int, duration time.Duration) error {
	err := b.exportDevice()
	if err != nil {
		return errors.Wrap(err, "failed to export pwm device")
	}

	// convert frequency from hz to period in ns
	period := 1000000000 / freq

	// duty_cycle sets volume
	// period / 2 sets max volume
	dc := period / 2

	// Kernel won't let us to write value into period
	// if it's less then value already set in duty_cycle.
	// So to avoid write errors we should always reset
	// duty_cycle to zero.
	// Unless we have the wirenboard 7 with stupid driver
	// that gives invalid argument error if value alread is zero.
	// So we need to double check it.
	dutyCycle, err := b.readValue("duty_cycle")
	if err != nil {
		return errors.Wrap(err, "failed to read duty_cycle")
	}

	if dutyCycle > 0 {
		err = b.writeValue("duty_cycle", 0)
		if err != nil {
			return errors.Wrap(err, "failed to reset duty_cycle")
		}
	}

	err = b.writeValue("period", period)
	if err != nil {
		return errors.Wrap(err, "failed to set pwm period")
	}

	err = b.writeValue("duty_cycle", dc)
	if err != nil {
		return errors.Wrap(err, "failed to set duty_cycle")
	}

	err = b.writeValue("enable", 1)
	if err != nil {
		return errors.Wrap(err, "failed to enable buzzer")
	}

	time.Sleep(duration)

	err = b.writeValue("enable", 0)
	if err != nil {
		return errors.Wrap(err, "failed to disable buzzer")
	}

	return nil
}

func (b *buzzer) exportDevice() error {
	_, err := os.Stat(filepath.Join(b.rootDev, b.pwmDev))
	if err == nil {
		return nil
	}

	err = b.sysfs.WriteValue(filepath.Join(b.rootDev, "export"), strconv.Itoa(int(b.port)))
	if err != nil {
		return errors.Errorf("failed to export %s node", b.pwmDev)
	}

	// give some time to kernel to export a node and create sysfs file
	time.Sleep(100 * time.Millisecond)

	_, err = os.Stat(filepath.Join(b.rootDev, b.pwmDev))
	return errors.Wrapf(err, "failed to access %s node", b.pwmDev)
}

func (b *buzzer) writeValue(node string, value int) error {
	err := b.sysfs.WriteValue(
		filepath.Join(b.rootDev, b.pwmDev, node),
		fmt.Sprintf("%d", value),
	)
	return errors.Wrapf(err, "failed to write value `%d` to `%s`", value, node)
}

func (b *buzzer) readValue(node string) (int, error) {
	val, err := b.sysfs.ReadValue(filepath.Join(b.rootDev, b.pwmDev, node))
	if err != nil {
		return 0, errors.Wrapf(err, "failed to read from node `%s`", node)
	}

	intVal, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		return 0, errors.Wrapf(err, "invalid value `%s`", val)
	}

	return intVal, nil
}
