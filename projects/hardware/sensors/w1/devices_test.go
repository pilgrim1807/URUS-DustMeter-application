package w1

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnumerateDevices(t *testing.T) {
	cases := []struct {
		name       string
		searchPath string
		expDevices []Device
		expErr     error
	}{
		{
			name:       "a-ok",
			searchPath: "testdata/devices",
			expDevices: []Device{
				{
					Name:   "12-000000abcdef",
					Family: 0x12,
					Serial: "000000abcdef",
					Driver: W1Other,
					Path:   "testdata/devices/12-000000abcdef",
				},
				{
					Name:   "28-00000ec0aa18",
					Family: W1ThermDS18B20,
					Serial: "00000ec0aa18",
					Driver: W1Therm,
					Path:   "testdata/devices/28-00000ec0aa18",
				},
			},
		},
		{
			name:       "no slave devices",
			searchPath: "testdata/no_slaves",
		},
		{
			name:       "no master devices",
			searchPath: "testdata/no_masters",
		},
		{
			name:       "invalid search path",
			searchPath: "testdata/no_path",
			expErr:     errors.New("failed to read directory testdata/no_path"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			enum := NewDeviceEnumerator(tc.searchPath)

			devices, err := enum.EnumerateDevices()
			if tc.expErr == nil {
				r.NoError(err)
				r.Equal(tc.expDevices, devices)
			} else {
				r.ErrorContains(err, tc.expErr.Error())
			}
		})
	}
}
