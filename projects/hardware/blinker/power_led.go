package blinker

import (
	"fmt"
	"time"

	a "urus.city/projects/hardware/blinker/actions"
)

// PowerLEDCases is the mapping from power statues to appropriate power LED
// blinking strategies.
func PowerLEDCases() map[PowerStatus]a.Action {
	blink := a.Sequence(
		a.SwitchOn(500*time.Millisecond),
		a.Sleep(500*time.Millisecond),
	)

	blinkOnceIn5sec := a.Sequence(
		blink,
		a.Sleep(4*time.Second),
	)

	blinkTwiceIn10sec := a.Sequence(
		blink,
		blink,
		a.Sleep(8*time.Second),
	)

	return map[PowerStatus]a.Action{
		{ExtPower: true, LowBatt: false}:  a.SwitchOn(a.Forever),
		{ExtPower: true, LowBatt: true}:   a.SwitchOn(a.Forever),
		{ExtPower: false, LowBatt: false}: blinkOnceIn5sec,
		{ExtPower: false, LowBatt: true}:  blinkTwiceIn10sec,
	}
}

// PowerStatus represents status of the power related stuff.
type PowerStatus struct {
	// ExtPower indicates whether the device has external power source
	// conntected.
	ExtPower bool
	// LowBatt indiactes whether the device's battery has low voltage.
	LowBatt bool
}

// Equal ...
func (s PowerStatus) Equal(other PowerStatus) bool {
	return s.ExtPower == other.ExtPower && s.LowBatt == other.LowBatt
}

// String ...
func (s PowerStatus) String() string {
	return fmt.Sprintf("{HasExternalPower=%v LowBattery=%v}", s.ExtPower, s.LowBatt)
}
