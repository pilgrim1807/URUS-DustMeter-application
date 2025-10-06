package aggregate

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

// MinMaxChannelConfig ...
type MinMaxChannelConfig struct {
	In     schema.Channel
	OutMin schema.Channel
	OutMax schema.Channel
}

// MinMaxParams ...
type MinMaxParams struct {
	Channels []MinMaxChannelConfig
}

// Validate ...
func (p *MinMaxParams) Validate() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.Channels, validation.Required),
	)
}

type aggregateMinMaxProvider struct {
	channels []MinMaxChannelConfig
}

var _ processor.AggregateProvider = (*aggregateMinMaxProvider)(nil)

// NewMinMaxAggregateProvider creates an aggregate provider which is used for
// computation of min and max values from given channels.
func NewMinMaxAggregateProvider(params MinMaxParams) (processor.AggregateProvider, error) {
	if err := params.Validate(); err != nil {
		return nil, errors.Wrap(err, "params validation")
	}

	return &aggregateMinMaxProvider{
		channels: params.Channels,
	}, nil
}

func (p *aggregateMinMaxProvider) NewAggregate() processor.Aggregate {
	return newMinMaxAggregate(p.channels)
}

func (p *aggregateMinMaxProvider) CheckSchema(inputSchema []schema.ChannelWithSyncGroups) ([]schema.ChannelWithSyncGroups, error) {
	inputs := lo.Map(p.channels, func(ch MinMaxChannelConfig, _ int) schema.Channel {
		return ch.In
	})

	_, err := schema.Check(
		inputSchema,
		schema.Independent(inputs...),
	)
	if err != nil {
		return nil, err
	}

	var outputs []schema.ChannelWithSyncGroups

	for _, ch := range p.channels {
		outputs = append(outputs, schema.ChannelWithSyncGroups{
			Channel: ch.OutMin,
			Groups:  nil,
		})
		outputs = append(outputs, schema.ChannelWithSyncGroups{
			Channel: ch.OutMax,
			Groups:  nil,
		})
	}

	return outputs, nil
}

func (p *aggregateMinMaxProvider) HashableParams() hashable.Hashable {
	return hashable.Tagged("MinMax", hashable.Map{
		"channels": hashable.UnorderedList(
			lo.Map(p.channels, func(cfg MinMaxChannelConfig, _ int) hashable.Hashable {
				return hashable.Map{
					"in":  hashable.String(cfg.In),
					"min": hashable.String(cfg.OutMin),
					"max": hashable.String(cfg.OutMax),
				}
			})...,
		),
	})
}

func (p *aggregateMinMaxProvider) Name() string {
	return "minmax"
}
