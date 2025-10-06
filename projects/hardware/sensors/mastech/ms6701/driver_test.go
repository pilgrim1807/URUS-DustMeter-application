package ms6701

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/wirenboard/gpio"
)

func TestAll(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	inputM := &inputMock{}
	defer inputM.AssertExpectations(t)

	powerOutputM := gpio.NewIOMock()
	defer powerOutputM.AssertExpectations(t)

	powerSwitchOutputM := gpio.NewIOMock()
	defer powerSwitchOutputM.AssertExpectations(t)

	modeSwitchOutputM := gpio.NewIOMock()
	defer modeSwitchOutputM.AssertExpectations(t)

	rangeSwitchOutputM := gpio.NewIOMock()
	defer rangeSwitchOutputM.AssertExpectations(t)

	var (
		// delay between switching power off and then on
		powerOffTime, powerOnTime time.Time
		// delay between pressing and releasing power on button on the device
		powerSwitchOnTime, powerSwitchOffTime time.Time
		// delay between pressing and releasing mode button on the device
		modeSwitchOnTime, modeSwitchOffTime time.Time
		//
		rangeSwitchOnTime, rangeSwitchOffTime [5]time.Time
	)

	powerOnCall := powerOutputM.On("Write", true).
		Run(saveCallTime(&powerOnTime)).
		Return(nil).
		Once().
		NotBefore(
			powerOutputM.On("Write", false).
				Run(saveCallTime(&powerOffTime)).
				Return(nil).
				Once(),
		)

	powerSwitchOffCall := powerSwitchOutputM.On("Write", false).
		Run(saveCallTime(&powerSwitchOffTime)).
		Return(nil).
		Once().
		NotBefore(
			powerSwitchOutputM.On("Write", true).
				Run(saveCallTime(&powerSwitchOnTime)).
				Return(nil).
				Once().
				NotBefore(powerOnCall),
		)

	modeSwitchOffCall := modeSwitchOutputM.On("Write", false).
		Run(saveCallTime(&modeSwitchOffTime)).
		Return(nil).
		Once().
		NotBefore(
			modeSwitchOutputM.On("Write", true).
				Run(saveCallTime(&modeSwitchOnTime)).
				Return(nil).
				Once().
				NotBefore(powerSwitchOffCall),
		)

	lastCall := modeSwitchOffCall
	for i := 0; i < 5; i++ {
		lastCall = rangeSwitchOutputM.On("Write", false).
			Run(saveCallTime(&rangeSwitchOffTime[i])).
			Return(nil).
			Once().
			NotBefore(
				rangeSwitchOutputM.On("Write", true).
					Run(saveCallTime(&rangeSwitchOnTime[i])).
					Return(nil).
					Once().
					NotBefore(lastCall),
			)
	}

	drv, err := New(Config{
		VoltageInput: inputM,
		PowerOutput:  powerOutputM,
		PowerSwitch:  powerSwitchOutputM,
		ModeSwitch:   modeSwitchOutputM,
		RangeSwitch:  rangeSwitchOutputM,
	})
	r.NoError(err)

	// expecting time between switching off power output and switching it on again to be about 1 second
	r.InDelta(1*time.Second, powerOnTime.Sub(powerOffTime), float64(100*time.Millisecond))
	// expecting time between pressing and releasing power button to be about 0.5 seconds
	r.InDelta(500*time.Millisecond, powerSwitchOffTime.Sub(powerSwitchOnTime), float64(100*time.Millisecond))
	// expecting the delay between releasing power switch button and pressing mode change button to be about 10 seconds
	r.InDelta(10*time.Second, modeSwitchOnTime.Sub(powerSwitchOffTime), float64(100*time.Millisecond))
	// expecting time between pressing and releasing mode button to be about 0.5 seconds
	r.InDelta(500*time.Millisecond, modeSwitchOffTime.Sub(modeSwitchOnTime), float64(100*time.Millisecond))
	// expecting time between releasing mode switch button and pressing range select button to be about 3 seconds
	r.InDelta(3*time.Second, rangeSwitchOnTime[0].Sub(modeSwitchOffTime), float64(100*time.Millisecond))

	for i := 0; i < 5; i++ {
		// expecting the delay between pressing and releasing range button to be about 0.5 seconds
		r.InDelta(500*time.Millisecond, rangeSwitchOffTime[i].Sub(rangeSwitchOnTime[i]), float64(100*time.Millisecond))

		if i > 0 {
			// expecting delay between pressing range button to be about 0.5 second
			r.InDelta(500*time.Millisecond, rangeSwitchOnTime[i].Sub(rangeSwitchOffTime[i-1]), float64(100*time.Millisecond))
		}
	}

	r.Equal([]schema.Channel{
		"volume",
	}, drv.OutputChannels())

	inputM.On("Value").
		Return(float64(555), nil).
		Once()

	val, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		"volume": 55.5,
	}, val)
}

type inputMock struct {
	mock.Mock
}

func (m *inputMock) Value() (float64, error) {
	args := m.Called()
	return args.Get(0).(float64), args.Error(1)
}

func saveCallTime(arg *time.Time) func(args mock.Arguments) {
	return func(args mock.Arguments) {
		*arg = time.Now()
	}
}
