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

func TestPolarToCartesian(t *testing.T) {
	tu.TestCombineOpCases(t, []tu.CombineOpTestCase{
		{
			Name: "ok",

			Op: lo.Must(newPolarToCartesianOp(PolarToCartesianParams{
				InChannelAngleDeg:  "in_deg",
				InChannelMagnitude: "in_magn",
				OutChannelU:        "out_u",
				OutChannelV:        "out_v",
			})),

			ExpInputChannels:  []schema.Channel{"in_deg", "in_magn"},
			ExpOutputChannels: []schema.Channel{"out_u", "out_v"},
			ExpHashableParams: hashable.Unit(),

			DataCases: []tu.CombineOpDataTestCase{
				{
					Name: "ok",

					In: data.Values{
						"in_deg":  10.0,
						"in_magn": 150.0,
					},

					ExpRes: data.Values{
						"out_u": -150.0 * math.Sin(2*math.Pi*10.0/360),
						"out_v": -150.0 * math.Cos(2*math.Pi*10.0/360),
					},
				},
			},
		},
	})
}
