package processor

import (
	"testing"

	"github.com/samber/lo"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	tu "urus.city/projects/hardware/engine/testutils"
)

func TestPPMToMgM3Op(t *testing.T) {
	tu.TestCombineOpCases(t, []tu.CombineOpTestCase{
		{
			Name: "ok",

			Op: lo.Must(newPPMToMgM3Op(PPMToMgM3Params{
				InChannelN: "n",
				InChannelP: "p",
				InChannelT: "t",
				Mu:         0.2,
				OutChannel: "res",
			})),

			ExpInputChannels:  []schema.Channel{"n", "p", "t"},
			ExpOutputChannels: []schema.Channel{"res"},
			ExpHashableParams: hashable.Map{
				"mu": hashable.Number(0.2),
			},

			DataCases: []tu.CombineOpDataTestCase{
				{
					Name: "ok",

					In: data.Values{
						"n": 10.0,
						"p": 150.0,
						"t": 30.0,
					},

					ExpRes: data.Values{
						"res": 0.2 * 10.0 * 150.0 * 1.20281 * 1e-4 / (30 + 273),
					},
				},
				{
					Name: "invalid temp",

					In: data.Values{
						"n": 10.0,
						"p": 150.0,
						"t": -300.0,
					},

					ExpError: "temperature is <= 273 (-300)",
				},
			},
		},
	})
}
