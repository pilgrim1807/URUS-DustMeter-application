package processor

import (
	"fmt"
	"strings"

	"github.com/samber/lo"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

type shuffleProvider struct {
	rules []ShuffleRule
}

var _ Provider = (*shuffleProvider)(nil)

// NewShuffleProvider makes a Shuffle processor provider.
//
// The provided processor's function is semantically similar to
// SQL's `SELECT x AS y`.
// With a list of rules, you tell it which channels to take from the input
// and under what names to return it in the output. Globbing is possible
// using "*" in the input and output channel names (see the test for examples).
func NewShuffleProvider(rules ...ShuffleRule) Provider {
	return &shuffleProvider{
		rules: rules,
	}
}

func (pprov *shuffleProvider) NewProcessor(ktx Context) (Processor, []schema.ChannelWithSyncGroups, error) {
	ktx.Logger().Infof("new proc %v%v", strings.Repeat("-", ktx.Depth()), pprov.Name())

	outSchema, rules, err := pprov.checkSchema(ktx.CurrentSchema())
	if err != nil {
		return nil, nil, ktx.ContextualizeError(err)
	}

	return newShuffleProcessor(rules), outSchema, nil
}

func (pprov *shuffleProvider) HashableParams() hashable.Hashable {
	return hashable.Tagged("Shuffle", hashable.UnorderedList(
		lo.Map(pprov.rules, func(r ShuffleRule, _ int) hashable.Hashable {
			return hashable.Map{
				"channel": hashable.String(r.Channel),
				"as":      hashable.String(r.As),
			}
		})...,
	))
}

func (*shuffleProvider) Name() string {
	return "shuffle"
}

func (pprov *shuffleProvider) checkSchema(inputSchema []schema.ChannelWithSyncGroups) ([]schema.ChannelWithSyncGroups, []ShuffleRule, error) {
	plainRules := []ShuffleRule{}
	globRules := []ShuffleRule{}
	takenChans := []schema.Channel{}

	// we split all the rules in two sets: glob rules (*) and plain rules
	for _, r := range pprov.rules {
		if r.Channel == "*" {
			globRules = append(globRules, r)
		} else {
			plainRules = append(plainRules, r)
			// if it's a normal rules, we consider its input channel as taken
			takenChans = append(takenChans, r.Channel)
		}
	}

	// exclude the taken channels from the input schema
	remainingChans := lo.Filter(inputSchema, func(chg schema.ChannelWithSyncGroups, _ int) bool {
		return !lo.Contains(takenChans, chg.Channel)
	})

	// apply the glob rules using only the remaining channels
	globbedRules := glob(globRules, schema.ExtractChannels(remainingChans))

	// globbing produces plain rules, we add it to the user defined plain rules and
	// here's the final expanded set of plain rules which will be used by the processor
	plainRules = append(plainRules, globbedRules...)

	requiredChannels := lo.Map(plainRules, func(ech ShuffleRule, _ int) schema.Channel {
		return ech.Channel
	})

	_, err := schema.Check(
		inputSchema,
		schema.Independent(requiredChannels...),
	)
	if err != nil {
		return nil, nil, err
	}

	outSchema := []schema.ChannelWithSyncGroups{}

	for _, r := range plainRules {
		inChan, found := lo.Find(inputSchema, func(inCh schema.ChannelWithSyncGroups) bool {
			return inCh.Channel == r.Channel
		})
		if !found {
			return nil, nil, fmt.Errorf("BUG: impossible: schema check validated all the needed channels are present")
		}

		outChan := inChan
		if r.As != "" {
			outChan.Channel = r.As
		}

		outSchema = append(outSchema, outChan)
	}

	return outSchema, plainRules, nil
}

func glob(rules []ShuffleRule, inChannels []schema.Channel) []ShuffleRule {
	return lo.FlatMap(rules, func(r ShuffleRule, _ int) []ShuffleRule {
		return r.Glob(inChannels)
	})
}
