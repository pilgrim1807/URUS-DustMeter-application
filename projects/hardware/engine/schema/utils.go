package schema

import (
	"strings"

	"github.com/samber/lo"
)

// ChanPath is a helper for constructing a "channel path" from parts.
// As a convention, the separator is "/". But this may change in the future,
// if, for example, it's inconvenient to address identifiers with slashes in them from
// expressions context.
func ChanPath(parts ...Channel) Channel {
	return strings.Join(parts, "/")
}

// ExtractChannels is a convenience function for situations
// when one has a list of channels with sync information
// but one needs only channel identifiers.
func ExtractChannels(chgs []ChannelWithSyncGroups) []Channel {
	if chgs == nil {
		return nil
	}

	return lo.Map(chgs, func(ch ChannelWithSyncGroups, _ int) Channel {
		return ch.Channel
	})
}

// CommonGroups finds all unique common sync groups among a list of channels.
func CommonGroups(chs []ChannelWithSyncGroups) []SyncGroup {
	listsOfGroups := lo.Map(chs, func(chg ChannelWithSyncGroups, _ int) []SyncGroup {
		return lo.Uniq(chg.Groups)
	})

	switch len(listsOfGroups) {
	case 0:
		return nil
	case 1:
		return listsOfGroups[0]
	}

	return lo.Reduce(
		listsOfGroups[1:],
		func(acc []SyncGroup, item []SyncGroup, _ int) []SyncGroup {
			return lo.Intersect(item, acc)
		},
		listsOfGroups[0],
	)
}

// UniqueGroups finds all unique sync groups among a list of channels.
// They are not necessarily common.
func UniqueGroups(chs []ChannelWithSyncGroups) []SyncGroup {
	return lo.Uniq(
		lo.FlatMap(chs, func(chg ChannelWithSyncGroups, _ int) []SyncGroup {
			return chg.Groups
		}),
	)
}
