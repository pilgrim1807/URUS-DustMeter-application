package sensors

import "context"

// Reading ...
type Reading struct {
	Name  string
	Value float64
}

// Sensor interface impelements basic sensor interface
type Sensor interface {
	Read(context.Context) ([]Reading, error)
}
