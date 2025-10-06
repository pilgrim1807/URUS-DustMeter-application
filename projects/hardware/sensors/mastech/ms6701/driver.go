package ms6701

import (
	"context"
	"time"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/blinker/actions"
	"urus.city/projects/hardware/blinker/actions/gpio"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

const (
	// time to wait after turning off power output
	devicePowerOffDelay = 1 * time.Second
	// time to wait after power on before starting to push buttons
	deviccePowerOnDelay = 2 * time.Second

	// time to wait after pressing power button
	devicePowerUpTime = 10 * time.Second
	// time to hold a button in pressed state
	switchOnTime = 500 * time.Millisecond
	// time to wait after mode switch
	modeSwitchDelay = 3 * time.Second
	// time to wait between pressing range button
	rangeSelectDelay = 500 * time.Millisecond
)

type driver struct {
	adcInput Input
}

var _ source.PollableSource = (*driver)(nil)

// New create new pollable source for Mastech MS6701.
func New(cfg Config) (source.PollableSource, error) {
	err := cfg.Validate()
	if err != nil {
		return nil, errors.Wrap(err, "validate config")
	}

	powerSwitch := Bind(
		actions.Sequence(
			actions.SwitchOff(devicePowerOffDelay),
			actions.Sleep(deviccePowerOnDelay),
		),
		actions.NewActionReceiver(gpio.NewSwitcher(cfg.PowerOutput)),
	)

	powerUp := Bind(
		actions.Sequence(
			actions.SwitchOn(switchOnTime),
			actions.Sleep(devicePowerUpTime),
		),
		actions.NewActionReceiver(gpio.NewSwitcher(cfg.PowerSwitch)),
	)

	modeSelect := Bind(
		actions.Sequence(
			actions.SwitchOn(switchOnTime),
			actions.Sleep(modeSwitchDelay),
		),
		actions.NewActionReceiver(gpio.NewSwitcher(cfg.ModeSwitch)),
	)

	rangeSelect := Bind(
		actions.Sequence(
			actions.SwitchOn(switchOnTime),
			actions.Sleep(rangeSelectDelay),
		),
		actions.NewActionReceiver(gpio.NewSwitcher(cfg.RangeSwitch)),
	)

	initSequence := Sequence(
		// switch power off and off to reset the device
		powerSwitch,
		// Hold power up button to switch device on
		powerUp,
		// Switch mode
		modeSelect,
		// Switch range by pressing range button 5 times
		Repeat(rangeSelect, 5),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err = initSequence.Do(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "run init sequence")
	}

	return &driver{
		adcInput: cfg.VoltageInput,
	}, nil
}

func (d *driver) OutputChannels() []schema.Channel {
	return []schema.Channel{
		ChannelVolume,
	}
}

func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	millivolts, err := d.adcInput.Value()
	if err != nil {
		return nil, errors.Wrap(err, "get adc value")
	}

	return data.Values{
		ChannelVolume: millivolts / 10, // 1 db = 10 millivolts
	}, nil
}
