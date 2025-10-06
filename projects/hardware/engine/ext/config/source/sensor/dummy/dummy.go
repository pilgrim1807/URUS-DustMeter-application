package dummy

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/dummy"
	"urus.city/projects/hardware/sensors/dummy/generators/random"
	"urus.city/projects/hardware/sensors/dummy/generators/static"
)

// StaticConfig parameters for static value generator.
type StaticConfig struct {
	// Channel is a channel name for data.
	// Required.
	Channel string `yaml:"channel" json:"channel"`
	// Value is a generated value.
	// Required.
	Value float64 `yaml:"value" json:"value"`
}

// Validate ...
func (params StaticConfig) Validate() error {
	return validation.ValidateStruct(&params,
		validation.Field(&params.Channel, validation.Required),
		validation.Field(&params.Value, validation.Required),
	)
}

// RandomConfig parameters for random generator.
type RandomConfig struct {
	// Channel is a channel name for data.
	// Required.
	Channel string `yaml:"channel" json:"channel"`
	// Multiplier is a multipler for random data generator.
	// Required.
	Multiplier float64 `yaml:"multiplier" json:"multiplier"`
}

// Validate ...
func (params RandomConfig) Validate() error {
	return validation.ValidateStruct(&params,
		validation.Field(&params.Channel, validation.Required),
		validation.Field(&params.Multiplier, validation.Required),
	)
}

// NewStaticGenerator creates new static generator source.
func NewStaticGenerator(params StaticConfig) (source.PollableSource, error) {
	if err := params.Validate(); err != nil {
		return nil, errors.Wrap(err, "validation failed")
	}

	g, err := static.New(static.Config{
		Value: params.Value,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to create generator")
	}

	return dummy.New(params.Channel, g), nil
}

// NewRandomGenerator new random generator source.
func NewRandomGenerator(params RandomConfig) (source.PollableSource, error) {
	if err := params.Validate(); err != nil {
		return nil, errors.Wrap(err, "validation failed")
	}

	g, err := random.New(random.Config{
		Multiplier: params.Multiplier,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to create generator")
	}

	return dummy.New(params.Channel, g), nil
}
