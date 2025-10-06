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

// CartesianToPolarParams ...
type CartesianToPolarParams struct {
	InChannelU          schema.Channel
	InChannelV          schema.Channel
	OutChannelAngleDeg  schema.Channel
	OutChannelMagnitude schema.Channel
}

// Validate ...
func (p *CartesianToPolarParams) Validate() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.InChannelU, validation.Required),
		validation.Field(&p.InChannelV, validation.Required),
		validation.Field(&p.OutChannelAngleDeg, validation.Required),
		validation.Field(&p.OutChannelMagnitude, validation.Required),
	)
}

// NewCartesianToPolarProvider creates a provider whose processor convertes
// cartesian coordinates to polar coordinates.
func NewCartesianToPolarProvider(params CartesianToPolarParams) (processor.Provider, error) {
	op, err := newCartesianToPolarOp(params)
	if err != nil {
		return nil, err
	}

	return processor.NewCombineProvider(op)
}

func newCartesianToPolarOp(params CartesianToPolarParams) (processor.CombineOp, error) {
	if err := params.Validate(); err != nil {
		return lo.Empty[processor.CombineOp](), errors.Wrapf(err, "params validation failed")
	}

	return &processor.CombineBasicOp{
		OpName:           "c2p",
		OpHashableParams: hashable.Unit(),
		OpInputChannels:  []schema.Channel{params.InChannelU, params.InChannelV},
		OpOutputChannels: []schema.Channel{params.OutChannelAngleDeg, params.OutChannelMagnitude},
		CombineFn: func(vals *data.ImmutableValues) (*data.ImmutableValues, error) {
			u := vals.GetWithDefault(params.InChannelU, 0)
			v := vals.GetWithDefault(params.InChannelV, 0)

			return data.BuildImmutableValues(func(b *data.ImmutableValuesBuilder) {
				// angle, degrees
				b.Set(params.OutChannelAngleDeg, math.Atan2(u, v)*360/2/math.Pi+180)
				// magnitude
				b.Set(params.OutChannelMagnitude, math.Sqrt(u*u+v*v))
			}), nil
		},
	}, nil
}
