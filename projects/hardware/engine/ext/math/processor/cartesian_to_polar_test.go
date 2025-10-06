package processor

import (
	"math"
	"testing"

	"github.com/samber/lo"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	tu "urus.city/projects/hardware/engine/testutils"
)

func TestCartesianToPolar(t *testing.T) {
	tu.TestCombineOpCases(t, []tu.CombineOpTestCase{
		{
			Name: "ok",

			Op: lo.Must(newCartesianToPolarOp(CartesianToPolarParams{
				InChannelU:          "in_u",
				InChannelV:          "in_v",
				OutChannelAngleDeg:  "out_deg",
				OutChannelMagnitude: "out_magn",
			})),

			ExpInputChannels:  []schema.Channel{"in_u", "in_v"},
			ExpOutputChannels: []schema.Channel{"out_deg", "out_magn"},
			ExpHashableParams: hashable.Unit(),

			DataCases: []tu.CombineOpDataTestCase{
				{
					Name: "ok",

					In: data.Values{
						"in_u": 10.0,
						"in_v": 150.0,
					},

					ExpRes: data.Values{
						"out_deg":  math.Atan2(10.0, 150.0)*360/2/math.Pi + 180,
						"out_magn": math.Sqrt(10*10 + 150*150),
					},
				},
			},
		},
	})
}
