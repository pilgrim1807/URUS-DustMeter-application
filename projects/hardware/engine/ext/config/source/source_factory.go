package source

import (
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/source"
)

type sourceFactory struct {
	cfact.Factory[parsed.Unit, source.RunnableSource]

	sourceCreator sourceCreator
}

var _ cfact.Factory[parsed.Unit, source.RunnableSource] = (*sourceFactory)(nil)

type sourceCreator interface {
	NewDebugKeyboard() source.RunnableSource
}

// NewSourceFactory creates new source factory.
// This factory can create following source kinds:
//
//	"debug::keyboard"
func NewSourceFactory() cfact.Factory[parsed.Unit, source.RunnableSource] {
	return newSourceFactoryWithSourceCreator(&sourceCreatorImpl{})
}

func newSourceFactoryWithSourceCreator(sourceCreator sourceCreator) cfact.Factory[parsed.Unit, source.RunnableSource] {
	sf := &sourceFactory{
		sourceCreator: sourceCreator,
	}

	sf.Factory = cfact.MapFactory[parsed.Unit, source.RunnableSource]{
		"debug::keyboard": cfact.MapParams(sf.mkKeyboard),
	}

	return sf
}

// DebugKeyboardConfig is the config for debug.Keyboard source.
type DebugKeyboardConfig struct{}

// Validate ...
func (c DebugKeyboardConfig) Validate() error {
	return nil
}

func (sf *sourceFactory) mkKeyboard(DebugKeyboardConfig) parsed.Value[parsed.Unit, source.RunnableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.RunnableSource, error) {
			return sf.sourceCreator.NewDebugKeyboard(), nil
		},
	)
}
