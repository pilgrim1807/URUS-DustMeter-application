package testutils

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

// CombineOpTestCase ...
type CombineOpTestCase struct {
	Name string
	Op   processor.CombineOp

	ExpInputChannels  []schema.Channel
	ExpOutputChannels []schema.Channel
	ExpHashableParams hashable.Hashable

	DataCases []CombineOpDataTestCase
}

// CombineOpDataTestCase ...
type CombineOpDataTestCase struct {
	Name string

	In data.Values

	ExpRes   data.Values
	ExpError string
}

// TestCombineOpCases is a helper for table-testing processor.CombineOp
// implementations.
func TestCombineOpCases(t *testing.T, cases []CombineOpTestCase) {
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			r := require.New(t)

			r.Equal(tc.ExpInputChannels, tc.Op.InputChannels())
			r.Equal(tc.ExpOutputChannels, tc.Op.OutputChannels())
			r.Equal(tc.ExpHashableParams, tc.Op.HashableParams())

			for _, dc := range tc.DataCases {
				t.Run(fmt.Sprintf("data:%v", dc.Name), func(t *testing.T) {
					r := require.New(t)

					res, err := tc.Op.Combine(dc.In.ToImmutable())
					if dc.ExpError != "" {
						r.Error(err)
						r.ErrorContains(err, dc.ExpError)
						return
					}

					r.NoError(err)
					r.Equal(dc.ExpRes, res.ToMutable())
				})
			}
		})
	}
}
