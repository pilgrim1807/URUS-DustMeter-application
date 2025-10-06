package filters

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// ThresholdConfig sets min and max values for filter.
type ThresholdConfig struct {
	Min float64
	Max float64
}

// Validate ...
func (c *ThresholdConfig) Validate() error {
	return validation.ValidateStruct(
		c,
		validation.Field(&c.Min, validation.Max(c.Max).Exclusive()),
		validation.Field(&c.Max, validation.Min(c.Min).Exclusive()),
	)
}

// ThresholdFilterConfig sets channels that must be filtered for threshold values.
type ThresholdFilterConfig map[schema.Channel]ThresholdConfig

// Validate ...
func (c ThresholdFilterConfig) Validate() error {
	errors := validation.Errors{}

	for name, val := range c {
		err := val.Validate()
		if err != nil {
			errors[name] = err
		}
	}

	return errors.Filter()

}

// ThresholdFilter is a simple threshold filter to filter values in specified range.
type ThresholdFilter struct {
	filters ThresholdFilterConfig
}

var _ ValueFilter = (*ThresholdFilter)(nil)

// NewThresholdFilter creates a new threshold filter.
func NewThresholdFilter(cfg ThresholdFilterConfig) (*ThresholdFilter, error) {
	err := cfg.Validate()
	if err != nil {
		return nil, errors.Wrap(err, "invalid filter config")
	}

	return &ThresholdFilter{
		filters: cfg,
	}, nil
}

// Process separates values within set threshold parameters from values exceeding threshold.
//
// Returns two set of values:
//
//	First set contains good values that don't exceed configured min and max settings (greater or equal than min and less or equal then max).
//	Second set contains bad values that exceed configured values (less than min or greater than max).
func (f *ThresholdFilter) Process(input data.Values) (data.Values, data.Values) {
	good := data.Values{}
	bad := data.Values{}

	for key, val := range input {
		if filter, ok := f.filters[key]; ok {
			if val < filter.Min || val > filter.Max {
				bad[key] = val
				continue
			}
		}
		good[key] = val
	}

	return good, bad
}
