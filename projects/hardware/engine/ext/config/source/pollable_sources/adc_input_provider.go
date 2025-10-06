package pollable_sources

import "urus.city/projects/hardware/sensors/linux/adc"

// ADCInput ...
type ADCInput interface {
	Value() (float64, error)
}

// ADCInputProvider ...
type ADCInputProvider interface {
	GetInput(name string, channel int) (ADCInput, error)
}

type adcInputProvider struct{}

var _ ADCInputProvider = (*adcInputProvider)(nil)

func (p *adcInputProvider) GetInput(name string, channel int) (ADCInput, error) {
	return adc.New(name, channel)
}

// NewADCInputProvider ...
func NewADCInputProvider() ADCInputProvider {
	return &adcInputProvider{}
}
