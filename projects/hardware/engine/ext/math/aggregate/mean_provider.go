package aggregate

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

type aggregateMeanProvider struct {
	channels   []MeanChannelConfig
	minSamples uint
}

var _ processor.AggregateProvider = (*aggregateMeanProvider)(nil)

// MeanParams ...
type MeanParams struct {
	Channels   []MeanChannelConfig
	MinSamples uint
}

// MeanChannelConfig ...
type MeanChannelConfig struct {
	In  schema.Channel
	Out schema.Channel
}

// Validate ...
func (p *MeanParams) Validate() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.Channels, validation.Required),
		validation.Field(&p.MinSamples, validation.Min(uint(0))),
	)
}

func (p *aggregateMeanProvider) NewAggregate() processor.Aggregate {
	return newMeanAggregate(p.channels, p.minSamples)
}

// NewMeanAggregateProvider creates an aggregate provider which is used for
// computation of arithmetic mean of values from given channels.
func NewMeanAggregateProvider(params MeanParams) (processor.AggregateProvider, error) {
	if err := params.Validate(); err != nil {
		return nil, errors.Wrapf(err, "params validation failed")
	}

	return &aggregateMeanProvider{
		channels:   params.Channels,
		minSamples: params.MinSamples,
	}, nil
}

func (p *aggregateMeanProvider) CheckSchema(inputSchema []schema.ChannelWithSyncGroups) ([]schema.ChannelWithSyncGroups, error) {
	_, err := schema.Check(
		inputSchema,
		schema.Independent(extractInChannels(p.channels)...),
	)
	if err != nil {
		return nil, err
	}

	return lo.Map(p.channels, func(ch MeanChannelConfig, _ int) schema.ChannelWithSyncGroups {
		return schema.ChannelWithSyncGroups{
			Channel: ch.Out,
			// NB: we set the groups to nil here, because it will be
			// overwritten by the window processor anyway
			Groups: nil,
		}
	}), nil
}

func (p *aggregateMeanProvider) HashableParams() hashable.Hashable {
	return hashable.Tagged("Mean", hashable.Map{
		"min_samples": hashable.Number(p.minSamples),
		"channels": hashable.UnorderedList(
			lo.Map(p.channels, func(cfg MeanChannelConfig, _ int) hashable.Hashable {
				return hashable.Map{
					"in":  hashable.String(cfg.In),
					"out": hashable.String(cfg.Out),
				}
			})...,
		),
	})
}

func (p *aggregateMeanProvider) Name() string {
	return "mean"
}

func extractInChannels(channels []MeanChannelConfig) []schema.Channel {
	return lo.Map(channels, func(cfg MeanChannelConfig, _ int) schema.Channel {
		return cfg.In
	})
}
