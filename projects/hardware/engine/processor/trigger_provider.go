package processor

import (
	"context"
	"strings"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

// TriggerParams ...
type TriggerParams struct {
	ControlledSources []SourceController
	Channels          []schema.Channel
	Duration          time.Duration
}

// Validate ...
func (params *TriggerParams) Validate() error {
	return validation.ValidateStruct(params,
		validation.Field(&params.ControlledSources, validation.Required),
		validation.Field(&params.Channels, validation.Required),
		validation.Field(&params.Duration, validation.Required, validation.Min(0).Exclusive()),
	)
}

// SourceController is the minimal interface a trigger needs to control a source.
type SourceController interface {
	// RunFor is called by the processor when the trigger fires.
	//
	// NB: Must not block! This method is expected to return as soon as possible,
	// otherwise the whole processing loop will stall.
	RunFor(context.Context, time.Duration) error
}

type triggerProvider struct {
	params TriggerParams
}

// NewTriggerProvider makes a Trigger processor provider.
//
// The processor calls RunFor() on each of the controlled sources when it
// enounters data in any of the channels it's configured to track.
func NewTriggerProvider(params TriggerParams) (Provider, error) {
	if err := params.Validate(); err != nil {
		return nil, errors.Wrapf(err, "params validation failed")
	}

	return &triggerProvider{
		params: params,
	}, nil
}

func (pprov *triggerProvider) NewProcessor(ktx Context) (Processor, []schema.ChannelWithSyncGroups, error) {
	ktx.Logger().Infof("new proc %v%v", strings.Repeat("-", ktx.Depth()), pprov.Name())

	err := pprov.checkSchema(ktx.CurrentSchema())
	if err != nil {
		return nil, nil, ktx.ContextualizeError(err)
	}

	return newTriggerProcessor(ktx, pprov.params), []schema.ChannelWithSyncGroups{}, nil
}

func (pprov *triggerProvider) HashableParams() hashable.Hashable {
	return hashable.Unit()
}

func (pprov *triggerProvider) Name() string {
	return "trigger"
}

func (pprov *triggerProvider) checkSchema(inputSchema []schema.ChannelWithSyncGroups) error {
	_, err := schema.Check(
		inputSchema,
		schema.Independent(pprov.params.Channels...),
	)
	return err
}
