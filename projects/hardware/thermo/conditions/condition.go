package conditions

import (
	"github.com/samber/lo"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// Comparator is a function used by condition to compare
// value to configured threshold.
type Comparator func(val float64) bool

// Condition used to check values for configured
// conditions.
type Condition interface {
	Check(values *data.ImmutableValues) bool
	Channels() []schema.Channel
}

// Channel creates a new condition checking a single channel.
func Channel(channel string, required bool, comparator Comparator) Condition {
	return &channelCond{
		channel:  channel,
		required: required,
		check:    comparator,
	}
}

type channelCond struct {
	channel  string
	required bool

	check Comparator
}

// Check takes a value from the configured channel and checks it
// using configured comparator function.
// If value not present for configured channel and condition
// is required then comparison result will be false.
// If value not present and the condition is optional then
// result will be true.
func (c *channelCond) Check(values *data.ImmutableValues) bool {
	val, found := values.Get(c.channel)
	if !found {
		return !c.required
	}
	return c.check(val)
}

// Channel returns the name of a channel configured for condition.
func (c *channelCond) Channels() []schema.Channel {
	return []schema.Channel{c.channel}
}

type andCond []Condition

// And creates a new 'and' condition which combines multiple Conditions
// with the logical AND. NB: And(empty list) == true (vacuous truth).
func And(conds ...Condition) Condition {
	return andCond(conds)
}

// Channels implements Condition.
func (c andCond) Channels() []schema.Channel {
	return lo.Uniq(lo.FlatMap(c, func(cond Condition, _ int) []schema.Channel {
		return cond.Channels()
	}))
}

// Check implements Condition.
func (c andCond) Check(values *data.ImmutableValues) bool {
	return lo.Reduce(c, func(agg bool, cond Condition, _ int) bool {
		return agg && cond.Check(values)
	}, true)
}
