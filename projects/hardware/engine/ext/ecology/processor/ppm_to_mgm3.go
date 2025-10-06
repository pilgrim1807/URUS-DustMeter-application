package processor

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

// PPMToMgM3Params ...
type PPMToMgM3Params struct {
	InChannelN schema.Channel
	InChannelP schema.Channel
	InChannelT schema.Channel
	Mu         float64
	OutChannel schema.Channel
}

// Validate ...
func (p *PPMToMgM3Params) Validate() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.InChannelN, validation.Required),
		validation.Field(&p.InChannelP, validation.Required),
		validation.Field(&p.InChannelT, validation.Required),
		validation.Field(&p.Mu, validation.Required, validation.Min(0.0).Exclusive()),
		validation.Field(&p.OutChannel, validation.Required),
	)
}

// NewPPMToMgM3Provider creates a provider whose processor converts PPM to mg/m^3.
func NewPPMToMgM3Provider(params PPMToMgM3Params) (processor.Provider, error) {
	op, err := newPPMToMgM3Op(params)
	if err != nil {
		return nil, err
	}

	return processor.NewCombineProvider(op)
}

func newPPMToMgM3Op(params PPMToMgM3Params) (processor.CombineOp, error) {
	if err := params.Validate(); err != nil {
		return lo.Empty[processor.CombineOp](), errors.Wrapf(err, "params validation failed")
	}

	return &processor.CombineBasicOp{
		OpName: "ppm_to_mgm3",
		OpHashableParams: hashable.Map{
			"mu": hashable.Number(params.Mu),
		},
		OpInputChannels:  []schema.Channel{params.InChannelN, params.InChannelP, params.InChannelT},
		OpOutputChannels: []schema.Channel{params.OutChannel},
		CombineFn: func(vals *data.ImmutableValues) (*data.ImmutableValues, error) {
			n := vals.GetWithDefault(params.InChannelN, 0)
			p := vals.GetWithDefault(params.InChannelP, 0)
			t := vals.GetWithDefault(params.InChannelT, 0)

			if t <= -273 {
				return nil, fmt.Errorf("temperature is <= 273 (%v)", t)
			}

			return data.BuildImmutableValues(func(b *data.ImmutableValuesBuilder) {
				b.Set(params.OutChannel, params.Mu*n*p*1.20281*1e-4/(t+273))
			}), nil
		},
	}, nil
}
