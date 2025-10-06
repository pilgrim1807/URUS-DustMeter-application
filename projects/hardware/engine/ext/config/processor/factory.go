package processor

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	th "urus.city/projects/hardware/common/go/types/time_helpers"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	eproc "urus.city/projects/hardware/engine/ext/ecology/processor"
	mproc "urus.city/projects/hardware/engine/ext/math/processor"
	"urus.city/projects/hardware/engine/processor"
)

type procFactory struct {
	cfact.Factory[parsed.Unit, processor.Provider]

	tzOffset    time.Duration
	procCreator procCreator
}

var _ cfact.Factory[parsed.Unit, processor.Provider] = (*procFactory)(nil)

type procCreator interface {
	// math

	NewCartesianToPolar(mproc.CartesianToPolarParams) (processor.Provider, error)
	NewPolarToCartesian(mproc.PolarToCartesianParams) (processor.Provider, error)

	// eco

	NewWindAvg(eproc.WindAvgParams) (processor.Provider, error)
	NewPPMToMgM3(eproc.PPMToMgM3Params) (processor.Provider, error)

	// debug
	NewDebugPeek() processor.Provider
}

// NewProcessorFactory returns a factory with all known processors.
// Available processor kinds:
//
//	"math::cartesian_to_polar"
//	"math::polar_to_cartesian"
//	"eco::wind_avg"
//	"eco::ppm_to_mgm3"
//	"debug::peek"
func NewProcessorFactory(tzOffset time.Duration) cfact.Factory[parsed.Unit, processor.Provider] {
	return newProcFactoryWithProcCreator(tzOffset, &procCreatorImpl{})
}

func newProcFactoryWithProcCreator(tzOffset time.Duration, procCreator procCreator) cfact.Factory[parsed.Unit, processor.Provider] {
	pf := &procFactory{
		tzOffset:    tzOffset,
		procCreator: procCreator,
	}

	pf.Factory = cfact.MapFactory[parsed.Unit, processor.Provider]{
		"math::cartesian_to_polar": cfact.MapParams(pf.makeCartesianToPolar),
		"math::polar_to_cartesian": cfact.MapParams(pf.makePolarToCartesian),

		"eco::wind_avg":    cfact.MapParams(pf.makeWindAvgProc),
		"eco::ppm_to_mgm3": cfact.MapParams(pf.makePPMToMgM3),

		"debug::peek": cfact.MapParams(pf.makeDebugPeek),
	}

	return pf
}

// CartesianToPolarConfig is the config for the math::CartesianToPolar processor.
type CartesianToPolarConfig struct {
	// Input channel for the vector conmonent U.
	// Required.
	InChannelU string `yaml:"in_channel_u" json:"in_channel_u"`
	// Input channel for the vector conmonent U.
	// Required.
	InChannelV string `yaml:"in_channel_v" json:"in_channel_v"`

	// Output channel for the angle in degrees.
	// Required.
	OutChannelAngleDeg string `yaml:"out_channel_angle_deg" json:"out_channel_angle_deg"`
	// Output channel for the magnitude.
	// Required.
	OutChannelMagnitude string `yaml:"out_channel_magnitude" json:"out_channel_magnitude"`
}

// Validate ...
func (c CartesianToPolarConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.InChannelU, validation.Required),
		validation.Field(&c.InChannelV, validation.Required),
		validation.Field(&c.OutChannelAngleDeg, validation.Required),
		validation.Field(&c.OutChannelMagnitude, validation.Required),
	)
}

func (pf *procFactory) makeCartesianToPolar(pcfg CartesianToPolarConfig) parsed.Value[parsed.Unit, processor.Provider] {
	return parsed.Ok(
		func(parsed.Unit) (processor.Provider, error) {
			return pf.procCreator.NewCartesianToPolar(mproc.CartesianToPolarParams{
				InChannelU:          pcfg.InChannelU,
				InChannelV:          pcfg.InChannelV,
				OutChannelAngleDeg:  pcfg.OutChannelAngleDeg,
				OutChannelMagnitude: pcfg.OutChannelMagnitude,
			})
		},
	)
}

// PolarToCartesianConfig is the config for the math::PolarToCartesian processor.
type PolarToCartesianConfig struct {
	// Input channel for the angle in degrees.
	// Required.
	InChannelAngleDeg string `yaml:"in_channel_angle_deg" json:"in_channel_angle_deg"`
	// Input channel for the magnitude.
	// Required.
	InChannelMagnitude string `yaml:"in_channel_magnitude" json:"in_channel_magnitude"`

	// Output channel for the vector conmonent U.
	// Required.
	OutChannelU string `yaml:"out_channel_u" json:"out_channel_u"`
	// Output channel for the vector conmonent U.
	// Required.
	OutChannelV string `yaml:"out_channel_v" json:"out_channel_v"`
}

// Validate ...
func (c PolarToCartesianConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.InChannelAngleDeg, validation.Required),
		validation.Field(&c.InChannelMagnitude, validation.Required),
		validation.Field(&c.OutChannelU, validation.Required),
		validation.Field(&c.OutChannelV, validation.Required),
	)
}

func (pf *procFactory) makePolarToCartesian(pcfg PolarToCartesianConfig) parsed.Value[parsed.Unit, processor.Provider] {
	return parsed.Ok(
		func(parsed.Unit) (processor.Provider, error) {
			return pf.procCreator.NewPolarToCartesian(mproc.PolarToCartesianParams{
				InChannelAngleDeg:  pcfg.InChannelAngleDeg,
				InChannelMagnitude: pcfg.InChannelMagnitude,
				OutChannelU:        pcfg.OutChannelU,
				OutChannelV:        pcfg.OutChannelV,
			})
		},
	)
}

// WindAvgConfig is the config for the eco::WindAvg processor.
type WindAvgConfig struct {
	// Input channel for the wind direction angle in degrees.
	// Required.
	InChannelAngleDeg string `yaml:"in_channel_angle_deg" json:"in_channel_angle_deg"`
	// Input channel for the wind speed magnitude.
	// Required.
	InChannelMagnitude string `yaml:"in_channel_magnitude" json:"in_channel_magnitude"`
	// Window size.
	// Required. Must be > 0.
	WindowSize time.Duration `yaml:"window_size" json:"window_size"`
	// Minimum samples in one window to count it as valid.
	// Must be >= 0. Default is 0.
	WindowMinSamples int `yaml:"window_min_samples" json:"window_min_samples"`
	// Output channel for the averaged wind direction angle in degrees.
	// Required.
	OutChannelAngleDeg string `yaml:"out_channel_angle_deg" json:"out_channel_angle_deg"`
	// Output channel for the averaged wind speed magnitude.
	// Required.
	OutChannelMagnitude string `yaml:"out_channel_magnitude" json:"out_channel_magnitude"`
}

// Validate ...
func (c WindAvgConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.InChannelAngleDeg, validation.Required),
		validation.Field(&c.InChannelMagnitude, validation.Required),
		validation.Field(&c.WindowSize, validation.Required, validation.Min(0).Exclusive()),
		validation.Field(&c.WindowMinSamples, validation.Min(0)),
		validation.Field(&c.OutChannelAngleDeg, validation.Required),
		validation.Field(&c.OutChannelMagnitude, validation.Required),
	)
}

func (pf *procFactory) makeWindAvgProc(pcfg WindAvgConfig) parsed.Value[parsed.Unit, processor.Provider] {
	return parsed.Ok(
		func(parsed.Unit) (processor.Provider, error) {
			return pf.procCreator.NewWindAvg(eproc.WindAvgParams{
				InChannelAngleDeg:   pcfg.InChannelAngleDeg,
				InChannelMagnitude:  pcfg.InChannelMagnitude,
				Window:              pf.windowWithTZOffset(pcfg.WindowSize),
				WindowMinSamples:    uint(pcfg.WindowMinSamples),
				OutChannelAngleDeg:  pcfg.OutChannelAngleDeg,
				OutChannelMagnitude: pcfg.OutChannelMagnitude,
			})
		},
	)
}

// PpmToMgM3Config is the config for the math::PpmToMgM3 processor.
type PpmToMgM3Config struct {
	// Input channel for the concentration.
	// Required.
	NChannel string `yaml:"in_channel_n" json:"in_channel_n"`
	// Input channel for the pressure.
	// Required.
	PChannel string `yaml:"in_channel_p" json:"in_channel_p"`
	// Input channel for the temperature.
	// Required.
	TChannel string `yaml:"in_channel_t" json:"in_channel_t"`
	// The Mu value of the gas.
	// Required. Must be > 0.
	Mu float64 `yaml:"mu" json:"mu"`

	// Output channel for the value in mg/m^3.
	// Required.
	OutChannel string `yaml:"out_channel" json:"out_channel"`
}

// Validate ...
func (c PpmToMgM3Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.NChannel, validation.Required),
		validation.Field(&c.PChannel, validation.Required),
		validation.Field(&c.TChannel, validation.Required),
		validation.Field(&c.Mu, validation.Required, validation.Min(0).Exclusive()),
		validation.Field(&c.OutChannel, validation.Required),
	)
}

func (pf *procFactory) makePPMToMgM3(pcfg PpmToMgM3Config) parsed.Value[parsed.Unit, processor.Provider] {
	return parsed.Ok(
		func(parsed.Unit) (processor.Provider, error) {
			return pf.procCreator.NewPPMToMgM3(eproc.PPMToMgM3Params{
				InChannelN: pcfg.NChannel,
				InChannelP: pcfg.PChannel,
				InChannelT: pcfg.TChannel,
				Mu:         pcfg.Mu,
				OutChannel: pcfg.OutChannel,
			})
		},
	)
}

// DebugPeekConfig is the config for debug.Peek processor.
type DebugPeekConfig struct{}

// Validate ...
func (c DebugPeekConfig) Validate() error {
	return nil
}

func (pf *procFactory) makeDebugPeek(DebugPeekConfig) parsed.Value[parsed.Unit, processor.Provider] {
	return parsed.Ok(
		func(parsed.Unit) (processor.Provider, error) {
			return pf.procCreator.NewDebugPeek(), nil
		},
	)
}

func (pf *procFactory) windowWithTZOffset(size time.Duration) th.Window {
	return th.
		WindowOfSize(size).
		WithTimezoneOffset(pf.tzOffset)
}
