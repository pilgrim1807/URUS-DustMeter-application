package locator

import (
	"context"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/locators"
)

// LocationInjectorConfig is a config for location injector processor.
type LocationInjectorConfig struct {
	// Locator used to get GPS coordinates.
	// Required.
	Locator locators.Locator
	// LonChannel is a channel name to store longitude.
	// Required.
	LonChannel string
	// LatChannel is a channel name to store latitude.
	// Required.
	LatChannel string
	// FailOnError if set true then processor will return error on locator error.
	// If set to false then locator error will be ignored and logged.
	FailOnError bool
	// FallbackLocation is a location that will be used if FailOnError is false
	// and locator returned an error.
	FallbackLocation locators.LocationInfo
}

// Validate ...
func (c *LocationInjectorConfig) Validate() error {
	return validation.ValidateStruct(
		c,
		validation.Field(&c.Locator, validation.Required),
		validation.Field(&c.LonChannel, validation.Required),
		validation.Field(&c.LatChannel, validation.Required),
	)
}

type locationInjectorProcessor struct {
	locator          locators.Locator
	lonChannel       string
	latChannel       string
	failOnError      bool
	fallbackLocation locators.LocationInfo
}

func newLocationInjectorProcessor(cfg LocationInjectorConfig) processor.Processor {
	return &locationInjectorProcessor{
		locator:          cfg.Locator,
		lonChannel:       cfg.LonChannel,
		latChannel:       cfg.LatChannel,
		failOnError:      cfg.FailOnError,
		fallbackLocation: cfg.FallbackLocation,
	}
}

// Process adds GPS location channels to data.
func (p *locationInjectorProcessor) Process(ctx context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	loc, err := p.locator.Locate(ctx)
	if err != nil {
		err = errors.Wrap(err, ("failed to get GPS coordinates"))
		log.Error(err)

		if p.failOnError {
			return nil, err
		}

		loc = &p.fallbackLocation
	}

	return []*data.ImmutableData{
		d.WithValues(
			d.Values().
				Set(p.latChannel, loc.Latitude).
				Set(p.lonChannel, loc.Longitude),
		),
	}, nil
}
