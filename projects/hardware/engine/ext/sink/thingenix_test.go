package sink

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/locators"
	sendersM "urus.city/projects/hardware/senders/mock"
	"urus.city/projects/hardware/sensors"
)

func TestThingenixSinkParamsValidation(t *testing.T) {
	vtu.RunValidationTests(t, []vtu.TestCase{
		{
			Name: "valid params",
			In: &ThingenixSinkParams{
				Endpoint:         "http://expample.com/api",
				Token:            "SECRET_TOKEN",
				DeviceExtID:      "some_id",
				Context:          "some_context",
				LatitudeChannel:  "lan",
				LongitudeChannel: "lon",
			},
		},
		{
			Name: "empty params",
			In:   &ThingenixSinkParams{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Endpoint", "validation_required").
				PresentWithCode("Token", "validation_required").
				PresentWithCode("DeviceExtID", "validation_required").
				PresentWithCode("Context", "validation_required").
				PresentWithCode("LatitudeChannel", "validation_required").
				PresentWithCode("LongitudeChannel", "validation_required"),
		},
		{
			Name: "invalid url",
			In: &ThingenixSinkParams{
				Endpoint:         "this is not right",
				Token:            "SECRET_TOKEN",
				DeviceExtID:      "some_id",
				Context:          "some_context",
				LatitudeChannel:  "lan",
				LongitudeChannel: "lon",
			},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Endpoint", "validation_is_url"),
		},
	})
}

func TestThingenixSinkProcess(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()
	now := time.Date(2022, time.December, 1, 0, 0, 0, 0, time.UTC)
	location := &locators.LocationInfo{
		Latitude:  10,
		Longitude: 20,
	}

	senderM := sendersM.New()
	defer senderM.AssertExpectations(t)

	senderM.On(
		"Send",
		now,
		location,
		mock.AnythingOfType("[]sensors.Reading"),
	).Run(func(args mock.Arguments) {
		li := args.Get(1).(*locators.LocationInfo)
		r.Equal(location, li)

		readings := args.Get(2).([]sensors.Reading)
		r.ElementsMatch([]sensors.Reading{
			{
				Name:  "a",
				Value: 1,
			},
			{
				Name:  "b",
				Value: 2,
			},
		}, readings)
	}).Return(nil).Once()

	sink, err := newThingenixSinkWithSender(senderM, "ch_lat", "ch_lon")
	r.NoError(err)

	err = sink.Process(ctx, data.Data{
		TimestampMS: tsms.FromTime(now),
		Values: data.Values{
			"ch_lat": 10,
			"ch_lon": 20,
			"a":      1,
			"b":      2,
			"c":      math.NaN(),
			"d":      math.Inf(1),
			"e":      math.Inf(-1),
		},
	}.ToImmutable())
	r.NoError(err)

	// missing location channels
	err = sink.Process(ctx, data.Data{
		TimestampMS: tsms.FromTime(now),
		Values: data.Values{
			"ch_lon": 20,
		},
	}.ToImmutable())
	r.EqualError(err, "no latitude channel in data")

	err = sink.Process(ctx, data.Data{
		TimestampMS: tsms.FromTime(now),
		Values: data.Values{
			"ch_lat": 20,
		},
	}.ToImmutable())
	r.EqualError(err, "no longitude channel in data")
}

func TestSchemaCheck(t *testing.T) {
	cases := []struct {
		name string

		inSchema []schema.ChannelWithSyncGroups
		expErr   *schema.CheckError
	}{
		{
			name: "a-ok",
			inSchema: []schema.ChannelWithSyncGroups{
				{
					Channel: "some_channel",
					Groups:  []schema.Channel{"a", "b", "c"},
				},
				{
					Channel: "lat_ch",
					Groups:  []schema.Channel{"a", "b", "c"},
				},
				{
					Channel: "lon_ch",
					Groups:  []schema.Channel{"a", "b", "c"},
				},
			},
		},
		{
			name: "missing channels",
			inSchema: []schema.ChannelWithSyncGroups{
				{
					Channel: "some_channel",
					Groups:  []schema.Channel{"a", "b", "c"},
				},
			},
			expErr: &schema.CheckError{
				MissingChannels: []schema.Channel{"lat_ch", "lon_ch"},
			},
		},
		{
			name: "wrong groups",
			inSchema: []schema.ChannelWithSyncGroups{
				{
					Channel: "lat_ch",
					Groups:  []schema.Channel{"d"},
				},
				{
					Channel: "lon_ch",
					Groups:  []schema.Channel{"e"},
				},
				{
					Channel: "some_channel",
					Groups:  []schema.Channel{"a", "b", "c"},
				},
			},
			expErr: &schema.CheckError{
				UnsyncGroups: [][]schema.ChannelWithSyncGroups{
					{
						{Channel: "lat_ch", Groups: []schema.SyncGroup{"d"}},
						{Channel: "lon_ch", Groups: []schema.SyncGroup{"e"}},
					},
					{
						{Channel: "lat_ch", Groups: []schema.SyncGroup{"d"}},
						{Channel: "lon_ch", Groups: []schema.SyncGroup{"e"}},
					},
					{
						{Channel: "lat_ch", Groups: []schema.SyncGroup{"d"}},
						{Channel: "lon_ch", Groups: []schema.SyncGroup{"e"}},
						{Channel: "some_channel", Groups: []schema.SyncGroup{"a", "b", "c"}},
					},
				},
			},
		},
		{
			name: "whatever",
			inSchema: []schema.ChannelWithSyncGroups{
				{
					Channel: "lat_ch",
					Groups:  []schema.Channel{"a", "b", "c"},
				},
				{
					Channel: "lon_ch",
					Groups:  []schema.Channel{"a", "b", "c"},
				},
				{
					Channel: "some_channel",
					Groups:  []schema.Channel{"x"},
				},
			},
			expErr: &schema.CheckError{
				UnsyncGroups: [][]schema.ChannelWithSyncGroups{
					{
						{Channel: "lat_ch", Groups: []schema.SyncGroup{"a", "b", "c"}},
						{Channel: "lon_ch", Groups: []schema.SyncGroup{"a", "b", "c"}},
						{Channel: "some_channel", Groups: []schema.SyncGroup{"x"}},
					},
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			senderM := sendersM.New()
			defer senderM.AssertExpectations(t)

			sink, err := newThingenixSinkWithSender(senderM, "lat_ch", "lon_ch")
			r.NoError(err)

			err = sink.CheckSchema(tc.inSchema)
			if tc.expErr == nil {
				r.NoError(err)
				return
			}

			r.Error(err)
			tc.expErr.InputChannels = tc.inSchema
			r.Equal(tc.expErr, err, err.Error())
		})
	}
}
