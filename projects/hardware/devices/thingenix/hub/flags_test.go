package hub

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFlags(t *testing.T) {
	cases := []struct {
		name string

		in Flags

		expHasExternalPower bool
		expIsCharging       bool
		expLowChargeLevel   bool
	}{
		{
			name: "HasExternalPower",

			in: 0b001,

			expHasExternalPower: true,
			expIsCharging:       false,
			expLowChargeLevel:   false,
		},
		{
			name: "HasExternalPower | IsCharging",

			in: 0b011,

			expHasExternalPower: true,
			expIsCharging:       true,
			expLowChargeLevel:   false,
		},
		{
			name: "all",

			in: 0b111,

			expHasExternalPower: true,
			expIsCharging:       true,
			expLowChargeLevel:   true,
		},
		{
			name: "none",

			in: 0b000,

			expHasExternalPower: false,
			expIsCharging:       false,
			expLowChargeLevel:   false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			r.Equal(tc.expHasExternalPower, tc.in.HasExternalPower(), "HasExternalPower")
			r.Equal(tc.expIsCharging, tc.in.IsCharging(), "IsCharging")
			r.Equal(tc.expLowChargeLevel, tc.in.LowChargeLevel(), "LowChargeLevel")
		})
	}
}
