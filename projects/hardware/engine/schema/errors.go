package schema

import (
	"fmt"
	"strings"

	"github.com/samber/lo"
)

// CheckError is returned by Check() and contains detailed
// information about what's wrong with the schema.
type CheckError struct {
	InputChannels     []ChannelWithSyncGroups
	MissingChannels   []Channel
	AmbiguousChannels []Channel
	UnsyncGroups      [][]ChannelWithSyncGroups
}

var _ error = (*CheckError)(nil)

func (e *CheckError) Error() string {
	res := fmt.Sprintf("schema check error: input channels: %v;", formatChannelsWithGroups(e.InputChannels))

	if len(e.MissingChannels) > 0 {
		res += fmt.Sprintf(" missing channels: %v;", formatChannels(e.MissingChannels))
	}

	if len(e.AmbiguousChannels) > 0 {
		res += fmt.Sprintf(" ambiguous channels: %v;", formatChannels(e.AmbiguousChannels))
	}

	if len(e.UnsyncGroups) > 0 {
		for _, chs := range e.UnsyncGroups {
			res += fmt.Sprintf(" channels don't have groups in common: %v;", formatChannelsWithGroups(chs))
		}
	}

	return res
}

func formatChannels(chs []Channel) string {
	return "[" + strings.Join(
		lo.Map(chs, func(ch Channel, _ int) string {
			return fmt.Sprintf("%v", ch)
		}),
		",",
	) + "]"
}

func formatChannelsWithGroups(chs []ChannelWithSyncGroups) string {
	return "[" + strings.Join(
		lo.Map(chs, func(ch ChannelWithSyncGroups, _ int) string {
			return formatChannelWithGroups(ch)
		}),
		", ",
	) + "]"
}

func formatChannelWithGroups(chg ChannelWithSyncGroups) string {
	return fmt.Sprintf("%v@{%v}", chg.Channel, strings.Join(chg.Groups, ","))
}
