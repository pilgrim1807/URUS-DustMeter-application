package processor

import (
	"math"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

// PolarToCartesianParams ...
type PolarToCartesianParams struct {
	InChannelAngleDeg  schema.Channel
	InChannelMagnitude schema.Channel
	OutChannelU        schema.Channel
	OutChannelV        schema.Channel
}

// Validate ...
func (p *PolarToCartesianParams) Validate() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.InChannelAngleDeg, validation.Required),
		validation.Field(&p.InChannelMagnitude, validation.Required),
		validation.Field(&p.OutChannelU, validation.Required),
		validation.Field(&p.OutChannelV, validation.Required),
	)
}

// NewPolarToCartesianProvider creates a provider whose processor convertes
// polar coordinates to cartesian coordinates.
func NewPolarToCartesianProvider(params PolarToCartesianParams) (processor.Provider, error) {
	op, err := newPolarToCartesianOp(params)
	if err != nil {
		return nil, err
	}

	return processor.NewCombineProvider(op)
}

func newPolarToCartesianOp(params PolarToCartesianParams) (processor.CombineOp, error) {
	if err := params.Validate(); err != nil {
		return lo.Empty[processor.CombineOp](), errors.Wrapf(err, "params validation failed")
	}

	return &processor.CombineBasicOp{
		OpName:           "p2c",
		OpHashableParams: hashable.Unit(),
		OpInputChannels:  []schema.Channel{params.InChannelAngleDeg, params.InChannelMagnitude},
		OpOutputChannels: []schema.Channel{params.OutChannelU, params.OutChannelV},
		CombineFn: func(vals *data.ImmutableValues) (*data.ImmutableValues, error) {
			ang := vals.GetWithDefault(params.InChannelAngleDeg, 0)
			magn := vals.GetWithDefault(params.InChannelMagnitude, 0)

			return data.BuildImmutableValues(func(b *data.ImmutableValuesBuilder) {
				// u
				b.Set(params.OutChannelU, -magn*math.Sin(2*math.Pi*ang/360))
				// magnitude
				b.Set(params.OutChannelV, -magn*math.Cos(2*math.Pi*ang/360))
			}), nil
		},
	}, nil
}
