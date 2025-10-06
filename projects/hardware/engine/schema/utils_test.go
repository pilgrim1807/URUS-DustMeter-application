package schema

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/exp/slices"
)

func TestCommonGroups(t *testing.T) {
	cases := []struct {
		name string

		inChans []ChannelWithSyncGroups

		expGroups []SyncGroup
	}{
		{
			name: "no channels",

			inChans: []ChannelWithSyncGroups{},

			expGroups: []SyncGroup{},
		},
		{
			name: "no match",

			inChans: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "b", Groups: []SyncGroup{"g2"}},
			},

			expGroups: []SyncGroup{},
		},
		{
			name: "no match: empty groups",

			inChans: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "b", Groups: []SyncGroup{}},
			},

			expGroups: []SyncGroup{},
		},
		{
			name: "some channels in common",

			inChans: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1", "g2", "g6"}},
				{Channel: "b", Groups: []SyncGroup{"g5", "g1", "g2"}},
			},

			expGroups: []SyncGroup{
				"g1",
				"g2",
			},
		},
		{
			name: "some channels in common: duplicate groups",

			inChans: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1", "g1", "g2", "g6"}},
				{Channel: "b", Groups: []SyncGroup{"g5", "g1", "g2"}},
			},

			expGroups: []SyncGroup{
				"g1",
				"g2",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := CommonGroups(tc.inChans)
			r.ElementsMatch(tc.expGroups, res)
		})
	}
}

func TestUniqueGroups(t *testing.T) {
	cases := []struct {
		name string

		inChans []ChannelWithSyncGroups

		expGroups []SyncGroup
	}{
		{
			name: "no channels",

			inChans: []ChannelWithSyncGroups{},

			expGroups: []SyncGroup{},
		},
		{
			name: "same group",

			inChans: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "b", Groups: []SyncGroup{"g1"}},
			},

			expGroups: []SyncGroup{
				"g1",
			},
		},
		{
			name: "different groups",

			inChans: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "b", Groups: []SyncGroup{"g1", "g2", "g3"}},
			},

			expGroups: []SyncGroup{
				"g1",
				"g2",
				"g3",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := UniqueGroups(tc.inChans)
			r.ElementsMatch(tc.expGroups, res)
		})
	}
}

func TestUniqueGroupsUsecases(t *testing.T) {
	// this test exists for demonstration purposes and to convince myself
	// the idea works

	r := require.New(t)

	// let's suppose we have input channels with different sync groups
	// and we want to inject location information
	inChannels := []ChannelWithSyncGroups{
		{Channel: "a", Groups: []SyncGroup{"g1"}},
		{Channel: "b", Groups: []SyncGroup{"g2", "g3"}},
	}

	// the location channels will be 'lat' and 'long'
	// we're gonna calculate the out schema
	outChannels := append(
		slices.Clone(inChannels),
		[]ChannelWithSyncGroups{
			{Channel: "lat", Groups: UniqueGroups(inChannels)},
			{Channel: "long", Groups: UniqueGroups(inChannels)},
		}...,
	)

	// check the output
	r.Equal(
		[]ChannelWithSyncGroups{
			{Channel: "a", Groups: []SyncGroup{"g1"}},
			{Channel: "b", Groups: []SyncGroup{"g2", "g3"}},
			{Channel: "lat", Groups: []SyncGroup{"g1", "g2", "g3"}},
			{Channel: "long", Groups: []SyncGroup{"g1", "g2", "g3"}},
		},
		outChannels,
	)

	// and now we want to add a current time channel to the previous out schema
	outChannelsWithTime := append(
		slices.Clone(outChannels),
		[]ChannelWithSyncGroups{
			{Channel: "time", Groups: UniqueGroups(outChannels)},
		}...,
	)

	// check the output
	r.Equal(
		[]ChannelWithSyncGroups{
			{Channel: "a", Groups: []SyncGroup{"g1"}},
			{Channel: "b", Groups: []SyncGroup{"g2", "g3"}},
			{Channel: "lat", Groups: []SyncGroup{"g1", "g2", "g3"}},
			{Channel: "long", Groups: []SyncGroup{"g1", "g2", "g3"}},
			{Channel: "time", Groups: []SyncGroup{"g1", "g2", "g3"}},
		},
		outChannelsWithTime,
	)
}
