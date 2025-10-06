package aggregate

import (
	"fmt"
	"math"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"google.golang.org/protobuf/proto"

	"urus.city/projects/hardware/engine/data"
	aproto "urus.city/projects/hardware/engine/ext/math/aggregate/proto"
	"urus.city/projects/hardware/engine/processor"
)

type minMaxAggregate struct {
	channels map[string]MinMaxChannelConfig

	byChannel map[string]*minMax
}

var _ processor.Aggregate = (*minMaxAggregate)(nil)

type minMax struct {
	Min float64
	Max float64
}

func newMinMaxAggregate(chCfg []MinMaxChannelConfig) processor.Aggregate {
	channels := lo.Associate(chCfg, func(ch MinMaxChannelConfig) (string, MinMaxChannelConfig) {
		return ch.In, ch
	})

	return &minMaxAggregate{
		channels:  channels,
		byChannel: map[string]*minMax{},
	}
}

func (a *minMaxAggregate) Update(vals data.Values) {
	for _, ch := range a.channels {
		if val, ok := vals[ch.In]; ok {
			if _, ok := a.byChannel[ch.In]; !ok {
				a.byChannel[ch.In] = &minMax{
					Min: val,
					Max: val,
				}
			}

			x := a.byChannel[ch.In]
			x.Min = math.Min(val, x.Min)
			x.Max = math.Max(val, x.Max)
		}
	}
}

func (a *minMaxAggregate) CurrentValues() data.Values {
	res := data.Values{}

	for ch, val := range a.byChannel {
		chCfg, ok := a.channels[ch]
		// this shouldn't happen unless there is a bug somewhere
		if !ok {
			panic(fmt.Sprintf("channel %s not configured", ch))
		}

		res[chCfg.OutMin] = val.Min
		res[chCfg.OutMax] = val.Max
	}
	return res
}

func (a *minMaxAggregate) MarshalState() ([]byte, error) {
	dto := &aproto.MinMaxState{
		ByChannel: lo.MapValues(a.byChannel, func(val *minMax, _ string) *aproto.MinAndMax {
			return &aproto.MinAndMax{
				Min: val.Min,
				Max: val.Max,
			}
		}),
	}
	data, err := proto.Marshal(dto)
	if err != nil {
		return nil, errors.Wrap(err, "marshal state")
	}

	return data, nil
}

func (a *minMaxAggregate) UnmarshalState(bs []byte) error {
	dto := &aproto.MinMaxState{}
	err := proto.Unmarshal(bs, dto)
	if err != nil {
		return errors.Wrap(err, "unmarshal state")
	}

	*a = minMaxAggregate{
		channels: a.channels,
		byChannel: lo.MapValues(dto.ByChannel, func(val *aproto.MinAndMax, _ string) *minMax {
			return &minMax{
				Min: val.Min,
				Max: val.Max,
			}
		}),
	}

	return nil
}
