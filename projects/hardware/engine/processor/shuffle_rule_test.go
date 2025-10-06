package processor

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/schema"
)

func TestShuffleRuleGlob(t *testing.T) {
	cases := []struct {
		name string

		rule   ShuffleRule
		schema []schema.Channel

		expRes []ShuffleRule
	}{
		{
			name: "no *",

			rule:   ShuffleRule{Channel: "a", As: "b"},
			schema: []schema.Channel{"a"},

			expRes: []ShuffleRule{
				{Channel: "a", As: "b"},
			},
		},
		{
			name: "with *",

			rule:   ShuffleRule{Channel: "*"},
			schema: []schema.Channel{"a"},

			expRes: []ShuffleRule{
				{Channel: "a"},
			},
		},
		{
			name: "with * and rename",

			rule:   ShuffleRule{Channel: "*", As: "pref/*"},
			schema: []schema.Channel{"a", "b"},

			expRes: []ShuffleRule{
				{Channel: "a", As: "pref/a"},
				{Channel: "b", As: "pref/b"},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := tc.rule.Glob(tc.schema)

			r.Equal(tc.expRes, res)
		})
	}
}
