package sink

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"

	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/ext/sink"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

type sinkFactory struct {
	cfact.Factory[parsed.Unit, processor.Sink]

	sinkCreator sinkCreator
}

var _ cfact.Factory[parsed.Unit, processor.Sink] = (*sinkFactory)(nil)

type sinkCreator interface {
	NewThingenixSink(sink.ThingenixSinkParams) (processor.Sink, error)
	NewDebugPeek() processor.Sink
}

// NewSinkFactory creates new factory with all known sinks.
// This factory can create following sink kinds:
//
//	"sink::thingenix"
//	"debug::peek"
func NewSinkFactory() cfact.Factory[parsed.Unit, processor.Sink] {
	sc := &sinkCreatorImpl{}

	return newSinkFactoryWithCreator(sc)
}

func newSinkFactoryWithCreator(sc sinkCreator) cfact.Factory[parsed.Unit, processor.Sink] {
	sf := &sinkFactory{
		sinkCreator: sc,
	}

	sf.Factory = cfact.MapFactory[parsed.Unit, processor.Sink]{
		"thingenix::json": cfact.MapParams(sf.makeThingenixSender),
		"debug::peek":     cfact.MapParams(sf.makeDebugPeek),
	}

	return sf
}

// ThingenixSinkConfig is the config for the thingenix sink.
type ThingenixSinkConfig struct {
	// Endpoint is an URL for thingenix receiver.
	// Required.
	Endpoint string `yaml:"endpoint" json:"endpoint"`
	// Token is an authorization token.
	// Required.
	Token string `yaml:"token" json:"token"`
	// DeviceExtID is a device external id for thingenix protocol.
	// Required.
	DeviceExtID string `yaml:"device_ext_id" json:"device_ext_id"`
	// Context is a context for thingenix protocol.
	// Required.
	Context string `yaml:"context" json:"context"`
	// LatitudeChannel the name a channel wich contains GPS latitude.
	// Required.
	LatitudeChannel schema.Channel `yaml:"latitude_channel" json:"latitude_channel"`
	// LongitudeChannel is the name of a channel wich contains GPS longitude.
	// Required.
	LongitudeChannel schema.Channel `yaml:"longitude_channel" json:"longitude_channel"`
}

// Validate ...
func (c ThingenixSinkConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Endpoint, validation.Required, is.URL),
		validation.Field(&c.Token, validation.Required),
		validation.Field(&c.DeviceExtID, validation.Required),
		validation.Field(&c.Context, validation.Required),
		validation.Field(&c.LatitudeChannel, validation.Required),
		validation.Field(&c.LongitudeChannel, validation.Required),
	)
}

func (sf *sinkFactory) makeThingenixSender(options ThingenixSinkConfig) parsed.Value[parsed.Unit, processor.Sink] {
	return parsed.Ok(
		func(parsed.Unit) (processor.Sink, error) {
			return sf.sinkCreator.NewThingenixSink(sink.ThingenixSinkParams{
				Endpoint:         options.Endpoint,
				Token:            options.Token,
				DeviceExtID:      options.DeviceExtID,
				Context:          options.Context,
				LatitudeChannel:  options.LatitudeChannel,
				LongitudeChannel: options.LongitudeChannel,
			})
		},
	)
}

// DebugPeekConfig is the config for debug.Peek sink.
type DebugPeekConfig struct{}

// Validate ...
func (c DebugPeekConfig) Validate() error {
	return nil
}

func (sf *sinkFactory) makeDebugPeek(DebugPeekConfig) parsed.Value[parsed.Unit, processor.Sink] {
	return parsed.Ok(
		func(parsed.Unit) (processor.Sink, error) {
			return sf.sinkCreator.NewDebugPeek(), nil
		},
	)
}
