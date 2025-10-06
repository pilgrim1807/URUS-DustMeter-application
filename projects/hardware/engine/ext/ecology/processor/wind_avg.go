package processor

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"

	th "urus.city/projects/hardware/common/go/types/time_helpers"
	"urus.city/projects/hardware/common/go/validationx"
	maggr "urus.city/projects/hardware/engine/ext/math/aggregate"
	mproc "urus.city/projects/hardware/engine/ext/math/processor"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

// WindAvgParams ...
type WindAvgParams struct {
	InChannelAngleDeg   schema.Channel
	InChannelMagnitude  schema.Channel
	Window              th.Window
	WindowMinSamples    uint
	OutChannelAngleDeg  schema.Channel
	OutChannelMagnitude schema.Channel
}

// Validate ...
func (p *WindAvgParams) Validate() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.InChannelAngleDeg, validation.Required),
		validation.Field(&p.InChannelMagnitude, validation.Required),
		validation.Field(&p.Window, validationx.NonZeroWindow()),
		validation.Field(&p.OutChannelAngleDeg, validation.Required),
		validation.Field(&p.OutChannelMagnitude, validation.Required),
	)
}

// NewWindAvgProvider creates a provider whose processor computes wind average
// with the same algorithm we use in "urus.city/projects/ecomon2/readings/aggregatorv3/procs/wind".
// It's implemented as a composition of more basic processors.
func NewWindAvgProvider(params WindAvgParams) (processor.Provider, error) {
	if err := params.Validate(); err != nil {
		return nil, errors.Wrapf(err, "params validation failed")
	}

	// convert polar coordinates (angle, magnitudfe) to cartesian (u, v)
	p2cProv, err := mproc.NewPolarToCartesianProvider(mproc.PolarToCartesianParams{
		InChannelAngleDeg:  params.InChannelAngleDeg,
		InChannelMagnitude: params.InChannelMagnitude,
		OutChannelU:        "u",
		OutChannelV:        "v",
	})
	if err != nil {
		return nil, errors.Wrapf(err, "failed to construct p2c provider")
	}

	meanAggr, err := maggr.NewMeanAggregateProvider(
		maggr.MeanParams{
			Channels: []maggr.MeanChannelConfig{
				{In: "u", Out: "u_mean"},
				{In: "v", Out: "v_mean"},
				{In: params.InChannelMagnitude, Out: "magn_mean"},
			},
			MinSamples: params.WindowMinSamples,
		},
	)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to construct mean aggregate provider")
	}

	// compute mean of three channels: u, v, magnitude
	windowProv := processor.NewWindowProvider(
		params.Window,
		meanAggr,
	)

	// convert cartesian (u, v) coordinates to polar (angle, magnitudfe)
	c2pProv, err := mproc.NewCartesianToPolarProvider(mproc.CartesianToPolarParams{
		InChannelU:          "u_mean",
		InChannelV:          "v_mean",
		OutChannelAngleDeg:  params.OutChannelAngleDeg,
		OutChannelMagnitude: "_unused",
	})
	if err != nil {
		return nil, errors.Wrapf(err, "failed to construct c2p provider")
	}

	return processor.NewPipelineProvider(
		processor.NewFanoutProvider(
			// convert coordinates
			p2cProv,
			// pass the original magnitude along
			processor.NewShuffleProvider(
				processor.ShuffleTake(params.InChannelMagnitude),
			),
		),

		// window mean of u,v, magnitude
		windowProv,

		processor.NewFanoutProvider(
			// convert averaged coordinates
			c2pProv,
			// pass the averaged magnitude
			processor.NewShuffleProvider(processor.ShuffleTake("magn_mean")),
		),

		processor.NewShuffleProvider(
			// take the vector-averaged angle
			processor.ShuffleTake(params.OutChannelAngleDeg),
			// take the averaged magnitude
			processor.
				ShuffleTake("magn_mean").
				RenameTo(params.OutChannelMagnitude),
		),
	), nil
}
