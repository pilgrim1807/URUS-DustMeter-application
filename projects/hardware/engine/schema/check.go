package schema

import (
	"github.com/samber/lo"
	"golang.org/x/exp/constraints"
	"golang.org/x/exp/slices"
)

// CheckRule represents a schema check rule, a list of those is passed to
// the `Check` function.
type CheckRule interface {
	// toGroups is private, because the implementation details may change
	// in the future and we don't want to break any external implementors.
	toGroups() [][]Channel
}

// Independent creates a rule which checks that the channels are present, but
// are not required to have any groups in common.
func Independent(chs ...Channel) CheckRule {
	return independent(chs)
}

type independent []Channel

func (r independent) toGroups() [][]Channel {
	return lo.Map(r, func(ch Channel, _ int) []Channel {
		return []Channel{ch}
	})
}

// SameGroup creates a rule which checks that the channels are present and
// have at least one group in common.
func SameGroup(chs ...Channel) CheckRule {
	return sameGroup(chs)
}

type sameGroup []Channel

func (r sameGroup) toGroups() [][]Channel {
	return [][]Channel{r}
}

// Check is used for "type-checking" schema by comparing input schema and
// requred schema (taking into account the optional in-sync requirement).
// It returns a list of matched channels on success or a detailed error
// on failure.
func Check(
	inputChannels []ChannelWithSyncGroups,
	rules ...CheckRule,
) ([]ChannelWithSyncGroups, error) {
	chanGroups := lo.FlatMap(rules, func(r CheckRule, _ int) [][]Channel {
		return r.toGroups()
	})
	requiredChannels := sort(lo.Uniq(lo.Flatten(chanGroups)))

	var matchingChans []ChannelWithSyncGroups
	var missingChannels []Channel
	var ambiguousChannels []ChannelWithSyncGroups

	for _, reqCh := range requiredChannels {
		mChans := lo.Filter(inputChannels, func(chg ChannelWithSyncGroups, _ int) bool {
			return chg.Channel == reqCh
		})

		switch len(mChans) {
		case 1:
			matchingChans = append(matchingChans, mChans[0])
		case 0:
			missingChannels = append(missingChannels, reqCh)
		default:
			ambiguousChannels = append(ambiguousChannels, mChans...)
		}
	}

	// check sync

	unsyncGroups := [][]ChannelWithSyncGroups{}

	for _, chGroup := range chanGroups {
		mChans := lo.Filter(inputChannels, func(chg ChannelWithSyncGroups, _ int) bool {
			return lo.Contains(chGroup, chg.Channel)
		})

		unsync := channelsWithoutCommonGroups(uniqByChannel(mChans))
		if len(unsync) > 0 {
			unsyncGroups = append(unsyncGroups, unsync)
		}
	}

	err := maybeError(inputChannels, missingChannels, ambiguousChannels, unsyncGroups)
	if err != nil {
		return nil, err
	}

	return matchingChans, nil
}

func channelsWithoutCommonGroups(chans []ChannelWithSyncGroups) []ChannelWithSyncGroups {
	res := []ChannelWithSyncGroups{}

	for i, chanA := range chans {
		for _, chanB := range chans[i:] {
			commonGroups := lo.Intersect(chanA.Groups, chanB.Groups)
			if len(commonGroups) == 0 {
				res = append(res, chanA, chanB)
			}
		}
	}

	return uniqByChannel(res)
}

func maybeError(
	inputChannels []ChannelWithSyncGroups,
	missingChannels []Channel,
	ambiguousChannels []ChannelWithSyncGroups,
	unsyncChannels [][]ChannelWithSyncGroups,
) *CheckError {
	if len(missingChannels) > 0 || len(ambiguousChannels) > 0 || len(unsyncChannels) > 0 {
		return &CheckError{
			InputChannels:     sortChannelsWithGroups(inputChannels),
			MissingChannels:   sort(missingChannels),
			AmbiguousChannels: sort(ExtractChannels(ambiguousChannels)),
			UnsyncGroups: nilIfEmpty(lo.Map(unsyncChannels, func(chs []ChannelWithSyncGroups, _ int) []ChannelWithSyncGroups {
				return sortChannelsWithGroups(chs)
			})),
		}
	}

	return nil
}

func sort[T constraints.Ordered](xs []T) []T {
	clone := slices.Clone(xs)
	slices.Sort(clone)
	return clone
}

func sortChannelsWithGroups(chs []ChannelWithSyncGroups) []ChannelWithSyncGroups {
	return sortBy(chs, func(a, b ChannelWithSyncGroups) bool {
		return a.Channel < b.Channel
	})
}


func sortBy[T any](xs []T, less func(T, T) bool) []T {
	clone := slices.Clone(xs)
	slices.SortFunc(clone, func(a, b T) int {
		if less(a, b) {
			return -1
		}
		if less(b, a) {
			return 1
		}
		return 0
	})
	return clone
}



func uniqByChannel(chs []ChannelWithSyncGroups) []ChannelWithSyncGroups {
	return lo.UniqBy(chs, func(chg ChannelWithSyncGroups) Channel {
		return chg.Channel
	})
}

func nilIfEmpty[T any](xs []T) []T {
	if len(xs) == 0 {
		return nil
	}

	return xs
}
