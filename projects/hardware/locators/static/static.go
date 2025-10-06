package static

import (
	"context"
	"encoding/json"

	"urus.city/projects/hardware/locators"
)

var _ locators.Locator = (*static)(nil)

func init() {
	locators.Register("static", func(opts json.RawMessage) (locators.Locator, error) {
		cfg, err := NewConfigFromJSON(opts)
		if err != nil {
			return nil, err
		}

		return New(cfg)
	})
}

type static struct {
	latitude  float64
	longitude float64
}

// New ...
func New(cfg Config) (locators.Locator, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &static{
		latitude:  cfg.Latitude,
		longitude: cfg.Longitude,
	}, nil
}

// Locate ...
func (p *static) Locate(context.Context) (*locators.LocationInfo, error) {
	return &locators.LocationInfo{
		Latitude:  p.latitude,
		Longitude: p.longitude,
	}, nil
}
