package schema

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name string

		inChannels []ChannelWithSyncGroups
		rules      []CheckRule

		expMtchingChannels []ChannelWithSyncGroups
		expErr             *CheckError
	}{
		{
			name: "simple check ok",

			inChannels: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "b", Groups: []SyncGroup{"g2"}},
			},
			rules: []CheckRule{
				Independent("a", "b"),
			},

			expMtchingChannels: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "b", Groups: []SyncGroup{"g2"}},
			},
			expErr: nil,
		},
		{
			name: "simple check ok: variation",

			inChannels: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "b", Groups: []SyncGroup{"g2"}},
			},
			rules: []CheckRule{
				SameGroup("a"),
				SameGroup("b"),
				SameGroup(),
			},

			expMtchingChannels: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "b", Groups: []SyncGroup{"g2"}},
			},
			expErr: nil,
		},
		{
			name: "check ok: channel in multiple groups",

			inChannels: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "b", Groups: []SyncGroup{"g2"}},
				{Channel: "location", Groups: []SyncGroup{"g1", "g2"}},
			},
			rules: []CheckRule{
				SameGroup("a", "location"),
				SameGroup("b", "location"),
			},

			expMtchingChannels: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "b", Groups: []SyncGroup{"g2"}},
				{Channel: "location", Groups: []SyncGroup{"g1", "g2"}},
			},
			expErr: nil,
		},
		{
			name: "empty everything",

			inChannels: []ChannelWithSyncGroups{},
			rules:      []CheckRule{},

			expMtchingChannels: nil,
			expErr:             nil,
		},
		{
			name: "missing channel",

			inChannels: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
			},
			rules: []CheckRule{
				Independent("a", "b"),
			},

			expMtchingChannels: nil,
			expErr: &CheckError{
				MissingChannels: []Channel{"b"},
			},
		},
		{
			name: "ambiguous channels",

			inChannels: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "a", Groups: []SyncGroup{"g2"}},
				{Channel: "b", Groups: []SyncGroup{"g1"}},
			},
			rules: []CheckRule{
				Independent("a"),
			},

			expMtchingChannels: nil,
			expErr: &CheckError{
				AmbiguousChannels: []Channel{"a", "a"},
			},
		},
		{
			name: "unsync channels: all same group",

			inChannels: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "b", Groups: []SyncGroup{"g1"}},
				{Channel: "c", Groups: []SyncGroup{"g2"}},
			},
			rules: []CheckRule{
				SameGroup("a", "b", "c"),
			},

			expMtchingChannels: nil,
			expErr: &CheckError{
				UnsyncGroups: [][]ChannelWithSyncGroups{
					{
						{Channel: "a", Groups: []SyncGroup{"g1"}},
						{Channel: "b", Groups: []SyncGroup{"g1"}},
						{Channel: "c", Groups: []SyncGroup{"g2"}},
					},
				},
			},
		},

		{
			name: "unsync channels: in one of the groups",

			inChannels: []ChannelWithSyncGroups{
				{Channel: "a", Groups: []SyncGroup{"g1"}},
				{Channel: "b", Groups: []SyncGroup{"g2"}},
				{Channel: "location", Groups: []SyncGroup{"g1"}},
			},
			rules: []CheckRule{
				SameGroup("a", "location"),
				SameGroup("b", "location"),
			},

			expMtchingChannels: nil,
			expErr: &CheckError{
				UnsyncGroups: [][]ChannelWithSyncGroups{
					{
						{Channel: "b", Groups: []SyncGroup{"g2"}},
						{Channel: "location", Groups: []SyncGroup{"g1"}},
					},
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			matchingChans, err := Check(tc.inChannels, tc.rules...)
			if tc.expErr == nil {
				r.NoError(err)
				r.Equal(tc.expMtchingChannels, matchingChans)
				return
			}
			r.Error(err)
			tc.expErr.InputChannels = tc.inChannels
			r.Equal(tc.expErr, err, err.Error())
		})
	}
}
