package aggregate

import (
	"github.com/samber/lo"
	"google.golang.org/protobuf/proto"

	"urus.city/projects/hardware/engine/data"
	aproto "urus.city/projects/hardware/engine/ext/math/aggregate/proto"
	"urus.city/projects/hardware/engine/processor"
)

type meanAggregate struct {
	// config
	Channels   []MeanChannelConfig
	MinSamples uint

	// state
	ByChannel map[string]*countAndSum
}

var _ processor.Aggregate = (*meanAggregate)(nil)

type countAndSum struct {
	Count uint64
	Sum   float64
}

func newMeanAggregate(channels []MeanChannelConfig, minSamples uint) processor.Aggregate {
	return &meanAggregate{
		Channels:   channels,
		MinSamples: minSamples,
		ByChannel:  map[string]*countAndSum{},
	}
}

func (a *meanAggregate) Update(vals data.Values) {
	for _, chc := range a.Channels {
		if val, ok := vals[chc.In]; ok {
			ch := chc.Out

			if _, ok := a.ByChannel[ch]; !ok {
				a.ByChannel[ch] = &countAndSum{}
			}

			x := a.ByChannel[ch]

			x.Count++
			x.Sum += val
		}
	}
}

func (a *meanAggregate) CurrentValues() data.Values {
	res := data.Values{}

	for ch, cns := range a.ByChannel {
		if cns.Count >= uint64(a.MinSamples) {
			res[ch] = cns.Sum / float64(cns.Count)
		}
	}

	return res
}

func (a *meanAggregate) MarshalState() ([]byte, error) {
	dto := &aproto.MeanState{
		ByChannel: lo.MapValues(a.ByChannel, func(cs *countAndSum, _ string) *aproto.CountAndSum {
			return &aproto.CountAndSum{
				Count: cs.Count,
				Sum:   cs.Sum,
			}
		}),
	}

	return proto.Marshal(dto)
}

func (a *meanAggregate) UnmarshalState(bs []byte) error {
	dto := &aproto.MeanState{}
	err := proto.Unmarshal(bs, dto)
	if err != nil {
		return err
	}

	*a = meanAggregate{
		Channels:   a.Channels,
		MinSamples: a.MinSamples,
		ByChannel: lo.MapValues(dto.ByChannel, func(cs *aproto.CountAndSum, _ string) *countAndSum {
			return &countAndSum{
				Count: cs.Count,
				Sum:   cs.Sum,
			}
		}),
	}

	return nil
}
