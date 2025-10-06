package pollable_sources

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/mastech/ms6701"
	"urus.city/projects/hardware/wirenboard/gpio"
)

func TestNewMS6701FactoryFn(t *testing.T) {
	r := require.New(t)

	mockCtrl := gomock.NewController(t)

	gpioM := NewMockGPIO(mockCtrl)
	adcInputProviderM := NewMockADCInputProvider(mockCtrl)
	srcM := NewMockPollableSource(mockCtrl)

	adcInputM := NewMockADCInput(mockCtrl)
	pwrOutM := gpio.NewIOMock()
	pwrSwM := gpio.NewIOMock()
	modeSwM := gpio.NewIOMock()
	rangeSwM := gpio.NewIOMock()

	gpioM.EXPECT().GetOutput("vout").Return(pwrOutM, nil).Times(1)
	gpioM.EXPECT().GetOutput("a2").Return(pwrSwM, nil).Times(1)
	gpioM.EXPECT().GetOutput("a3").Return(modeSwM, nil).Times(1)
	gpioM.EXPECT().GetOutput("a4").Return(rangeSwM, nil).Times(1)

	adcInputProviderM.EXPECT().GetInput("v1-input", 1).Return(adcInputM, nil).Times(1)

	factFn := NewMS6701FactoryFn(gpioM, adcInputProviderM, func(params ms6701.Config) (source.PollableSource, error) {
		r.Equal(ms6701.Config{
			VoltageInput: adcInputM,
			PowerOutput:  pwrOutM,
			PowerSwitch:  pwrSwM,
			ModeSwitch:   modeSwM,
			RangeSwitch:  rangeSwM,
		}, params)
		return srcM, nil
	})

	pSrc := factFn(MS6701Config{
		PowerOutput:    "vout",
		PowerBtnOutput: "a2",
		ModeBtnOutput:  "a3",
		RangeBtnOutput: "a4",
		ADCInput:       "v1-input",
		ADCChannel:     1,
	})
	r.NoError(pSrc.ParseError())

	src, err := pSrc.Build(parsed.U)
	r.NoError(err)
	r.Equal(srcM, src)
}
