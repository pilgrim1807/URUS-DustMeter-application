package locators

import "context"

// LocationInfo ...
type LocationInfo struct {
	Latitude  float64
	Longitude float64
}

// IsZero ...
func (l *LocationInfo) IsZero() bool {
	return l.Latitude == 0 && l.Longitude == 0
}

// Locator ...
type Locator interface {
	Locate(context.Context) (*LocationInfo, error)
}
