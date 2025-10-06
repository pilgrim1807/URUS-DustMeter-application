package processor

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	th "urus.city/projects/hardware/common/go/types/time_helpers"
	"urus.city/projects/ecomon2/readings"
	"urus.city/projects/ecomon2/readings/aggregatorv3/procs/wind"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	inmemstore "urus.city/projects/hardware/engine/processor/store/inmem"
	"urus.city/projects/hardware/engine/schema"
)

func TestWindAvgProviderProcessor(t *testing.T) {
	r := require.New(t)

	prov, err := NewWindAvgProvider(WindAvgParams{
		InChannelAngleDeg:   "in_angle",
		InChannelMagnitude:  "in_magn",
		Window:              th.WindowOfSize(10 * time.Millisecond),
		WindowMinSamples:    2,
		OutChannelAngleDeg:  "out_angle",
		OutChannelMagnitude: "out_magn",
	})
	r.NoError(err)

	proc, outSchema, err := prov.NewProcessor(
		processor.NewContext(inmemstore.New()).
			WithSchema([]schema.ChannelWithSyncGroups{
				{Channel: "in_angle", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "in_magn", Groups: []schema.SyncGroup{"g1"}},
			}),
	)
	r.NoError(err)

	outChannels := []schema.Channel{}
	outSyncGroups := []schema.SyncGroup{}

	for _, ch := range outSchema {
		outChannels = append(outChannels, ch.Channel)
		outSyncGroups = append(outSyncGroups, ch.Groups...)
	}

	r.ElementsMatch([]schema.Channel{"out_angle", "out_magn"}, outChannels)
	r.Len(lo.Uniq(outSyncGroups), 1, "expected the sync group to be the same for all out chans; got: %v", outSyncGroups)

	inputData := []data.Data{
		// window start ts=0
		{
			TimestampMS: 1,
			Values: data.Values{
				"in_angle": 45.0,
				"in_magn":  10.0,
			},
		},
		{
			TimestampMS: 2,
			Values: data.Values{
				"in_angle": 35.0,
				"in_magn":  15.0,
			},
		},
		// window start ts=10 (will be thrown away; not enough points; <2)
		{
			TimestampMS: 12,
			Values: data.Values{
				"in_angle": 135.0,
				"in_magn":  75.0,
			},
		},
		// window start ts=100
		{
			TimestampMS: 102,
			Values: data.Values{
				"in_angle": 135.0,
				"in_magn":  75.0,
			},
		},
		{
			TimestampMS: 109,
			Values: data.Values{
				"in_angle": 88.0,
				"in_magn":  33.0,
			},
		},
		// window start ts=120 (just to force last window emission)
		{
			TimestampMS: 122,
			Values: data.Values{
				"in_angle": 0,
				"in_magn":  0,
			},
		},
	}

	outputData := []data.Data{}

	for _, d := range inputData {
		out, err := proc.Process(context.Background(), d.ToImmutable())
		r.NoError(err)
		outputData = append(outputData, toMutData(out)...)
	}

	// sanity check: we expect two windows
	r.Len(outputData, 2)

	// compare data computed with our processer with data computed with the good old tested wind calc
	referenceInputData := wind.Data{}
	for _, d := range inputData[:len(inputData)-1] {
		referenceInputData.Speed = append(referenceInputData.Speed, readings.Reading{
			TimestampMS: d.TimestampMS,
			Value:       d.Values["in_magn"],
		})
		referenceInputData.Direction = append(referenceInputData.Direction, readings.Reading{
			TimestampMS: d.TimestampMS,
			Value:       d.Values["in_angle"],
		})
	}

	refData, err := wind.VectorAvgBucketedByTime(referenceInputData, wind.Params{
		WindowMinConfidence: 2,
		Window:              th.WindowOfSize(10 * time.Millisecond),
		JoinRadius:          0,
	})
	r.NoError(err)

	refDataConverted := lo.Map(refData, func(r wind.VectorReading, _ int) data.Data {
		return data.Data{
			TimestampMS: r.TimestampMS,
			Values: data.Values{
				"out_angle": r.Angle,
				"out_magn":  r.Magnitude,
			},
		}
	})

	r.Equal(
		refDataConverted,
		outputData,
	)
}

func toMutData(ds []*data.ImmutableData) []data.Data {
	return lo.Map(ds, func(d *data.ImmutableData, _ int) data.Data {
		return d.ToMutable()
	})
}

func toImmutData(ds []data.Data) []*data.ImmutableData {
	return lo.Map(ds, func(d data.Data, _ int) *data.ImmutableData {
		return d.ToImmutable()
	})
}
