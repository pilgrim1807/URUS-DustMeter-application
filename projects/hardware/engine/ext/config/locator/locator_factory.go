package locator

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/adapters/serial"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/locators"
)

type locatorFactory struct {
	cfact.Factory[parsed.Unit, locators.Locator]

	locatorCreator locatorCreator
	portmap        map[string]serial.Serial
}

var _ cfact.Factory[parsed.Unit, locators.Locator] = (*locatorFactory)(nil)

type locatorCreator interface {
	NewStatic(lat, lon float64) (locators.Locator, error)
	NewGPS(port serial.Serial) (locators.Locator, error)
}

// NewLocatorFactory returns a factory for all known locators.
// Available locator kinds:
//
//	"static" - locator always returns fixed location
//	"gps" - locator returning location from GPS module
func NewLocatorFactory(portmap map[string]serial.Serial) cfact.Factory[parsed.Unit, locators.Locator] {
	return newLocatorFactoryWithLocatorCreator(portmap, &locatorCreatorImpl{})
}

func newLocatorFactoryWithLocatorCreator(portmap map[string]serial.Serial, locatorCreator locatorCreator) cfact.Factory[parsed.Unit, locators.Locator] {
	sf := &locatorFactory{
		portmap:        portmap,
		locatorCreator: locatorCreator,
	}

	sf.Factory = cfact.MapFactory[parsed.Unit, locators.Locator]{
		"static": cfact.MapParams(sf.makeStaticLocator),
		"gps":    cfact.MapParams(sf.makeGPSLocator),
	}

	return sf
}

// StaticConfig is the config for static locator.
type StaticConfig struct {
	// Latitude.
	// Required.
	Latitude float64 `yaml:"latitude" json:"latitude"`
	// Longitude.
	// Required.
	Longitude float64 `yaml:"longitude" json:"longitude"`
}

// Validate ...
func (c StaticConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Latitude, validation.Required, validation.Min(-90.0), validation.Max(90.0)),
		validation.Field(&c.Longitude, validation.Required, validation.Min(-180.0), validation.Max(180.0)),
	)
}

func (f *locatorFactory) makeStaticLocator(options StaticConfig) parsed.Value[parsed.Unit, locators.Locator] {
	return parsed.Ok(
		func(parsed.Unit) (locators.Locator, error) {
			return f.locatorCreator.NewStatic(options.Latitude, options.Longitude)
		},
	)
}

// GPSConfig is the config for gps locator.
type GPSConfig struct {
	// PortName is a name of serial port used by GPS module.
	// Required.
	PortName string `yaml:"port_name" json:"port_name"`
}

// Validate ...
func (c GPSConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.PortName, validation.Required),
	)
}

func (f *locatorFactory) makeGPSLocator(options GPSConfig) parsed.Value[parsed.Unit, locators.Locator] {
	return parsed.Ok(
		func(parsed.Unit) (locators.Locator, error) {
			port, found := f.portmap[options.PortName]
			if !found {
				return nil, errors.Errorf("port %s not configured", options.PortName)
			}

			return f.locatorCreator.NewGPS(port)
		},
	)
}
