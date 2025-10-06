package processor

import (
	"strings"

	"github.com/samber/lo"

	"urus.city/projects/hardware/engine/schema"
)

// ShuffleRule contains the input and resulting channel names.
type ShuffleRule struct {
	Channel schema.Channel
	As      schema.Channel
}

// RenameTo ...
func (r ShuffleRule) RenameTo(to schema.Channel) ShuffleRule {
	r.As = to
	return r
}

// Glob is used to transform a rule containing a '*' (meaning take all)
// to a list of concrete rules (with the '*' expanded to channel names
// from a given list).
func (r ShuffleRule) Glob(channels []schema.Channel) []ShuffleRule {
	if r.Channel == "*" {
		return lo.Map(channels, func(ch schema.Channel, _ int) ShuffleRule {
			return ShuffleRule{
				Channel: ch,
				As:      strings.Replace(r.As, "*", ch, 1),
			}
		})
	}

	return []ShuffleRule{r}
}

// ShuffleTake ...
func ShuffleTake(channel schema.Channel) ShuffleRule {
	return ShuffleRule{Channel: channel}
}
