package locator

import (
	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/locators/gps"
	"urus.city/projects/hardware/locators/static"
)

type locatorCreatorImpl struct{}

var _ locatorCreator = (*locatorCreatorImpl)(nil)

// NewStatic ...
func (c *locatorCreatorImpl) NewStatic(lat, lon float64) (locators.Locator, error) {
	return static.New(static.Config{
		Latitude:  lat,
		Longitude: lon,
	})
}

// NewGPS ...
func (c *locatorCreatorImpl) NewGPS(port serial.Serial) (locators.Locator, error) {
	return gps.New(port)
}
