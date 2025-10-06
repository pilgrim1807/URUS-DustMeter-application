package locator

import (
	"context"
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	inmemstore "urus.city/projects/hardware/engine/processor/store/inmem"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/locators/mock"
)

func TestConfigValidation(t *testing.T) {
	vtu.RunValidationTests(t, []vtu.TestCase{
		{
			Name: "empty config",
			In:   &LocationInjectorConfig{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Locator", "validation_required").
				PresentWithCode("LonChannel", "validation_required").
				PresentWithCode("LatChannel", "validation_required"),
		},
		{
			Name: "valid config",
			In: &LocationInjectorConfig{
				Locator:    mock.New(),
				LonChannel: "lon",
				LatChannel: "lat",
			},
		},
	})
}

func TestOutSchema(t *testing.T) {
	r := require.New(t)

	prov, err := NewLocationInjectorProvider(LocationInjectorConfig{
		Locator:    mock.New(),
		LonChannel: "lon",
		LatChannel: "lat",
	})
	r.NoError(err)

	_, outSchema, err := prov.NewProcessor(
		processor.NewContext(inmemstore.New()).
			WithSchema([]schema.ChannelWithSyncGroups{
				{Channel: "channel_a", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "channel_b", Groups: []schema.SyncGroup{"g2"}},
			}),
	)
	r.NoError(err)

	outChannel := lo.Associate(outSchema, func(ch schema.ChannelWithSyncGroups) (string, []schema.SyncGroup) {
		return ch.Channel, ch.Groups
	})

	expChannels := map[string][]schema.SyncGroup{
		"channel_a": {"g1"},
		"channel_b": {"g2"},
		"lon":       {"g1", "g2"},
		"lat":       {"g1", "g2"},
	}

	r.ElementsMatch(
		lo.Keys(outChannel),
		[]string{"channel_a", "channel_b", "lon", "lat"},
	)

	for ch, groups := range expChannels {
		r.ElementsMatch(outChannel[ch], groups)
	}
}

func TestLocationInjectorProcessor(t *testing.T) {
	type testCase struct {
		name               string
		failOnLocatorError bool
		locatorErr         error
		expOut             []data.Data
		expErr             error
	}

	tcs := []testCase{
		{
			name: "a-ok",
			expOut: []data.Data{
				{
					TimestampMS: 1,
					Values: data.Values{
						"channel_a": 1,
						"channel_b": 2,
						"lat":       5,
						"lon":       10,
					},
				},
			},
		},
		{
			name:               "ignore locator error",
			failOnLocatorError: false,
			expOut: []data.Data{
				{
					TimestampMS: 1,
					Values: data.Values{
						"channel_a": 1,
						"channel_b": 2,
						"lat":       0,
						"lon":       0,
					},
				},
			},
			locatorErr: errors.New("the roof, the roof, the roof is on fire"),
		},
		{
			name:               "drop dead on error",
			failOnLocatorError: true,
			locatorErr:         errors.New("earth not found"),
			expErr:             errors.New("failed to get GPS coordinates: earth not found"),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			locatorM := mock.New()
			defer locatorM.AssertExpectations(t)

			if tc.locatorErr != nil {
				locatorM.On("Locate").Return((*locators.LocationInfo)(nil), tc.locatorErr).Once()
			} else {
				locatorM.On("Locate").Return(&locators.LocationInfo{
					Latitude:  5,
					Longitude: 10,
				}, nil).Once()
			}

			prov, err := NewLocationInjectorProvider(LocationInjectorConfig{
				Locator:     locatorM,
				LonChannel:  "lon",
				LatChannel:  "lat",
				FailOnError: tc.failOnLocatorError,
			})
			r.NoError(err)

			proc, _, err := prov.NewProcessor(
				processor.NewContext(inmemstore.New()).
					WithSchema([]schema.ChannelWithSyncGroups{
						{Channel: "channel_a", Groups: []schema.SyncGroup{"g1"}},
						{Channel: "channel_b", Groups: []schema.SyncGroup{"g2"}},
					}),
			)
			r.NoError(err)

			out, err := proc.Process(context.Background(), data.Data{
				TimestampMS: 1,
				Values: data.Values{
					"channel_a": 1,
					"channel_b": 2,
				},
			}.ToImmutable())

			if tc.expErr == nil {
				r.NoError(err)
				r.Equal(tc.expOut, toMutData(out))
			} else {
				r.EqualError(err, tc.expErr.Error())
			}
		})
	}
}

func toMutData(ds []*data.ImmutableData) []data.Data {
	return lo.Map(ds, func(d *data.ImmutableData, _ int) data.Data {
		return d.ToMutable()
	})
}
