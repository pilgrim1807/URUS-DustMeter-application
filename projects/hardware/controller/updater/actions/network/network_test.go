package network

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
)

func TestValidate(t *testing.T) {
	type testCase struct {
		name     string
		in       configureNetworkOptions
		expError vtu.ErrorMatcher
	}

	tcs := []testCase{
		{
			name: "empty config",
			in:   configureNetworkOptions{},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Interface", "validation_required").
				PresentWithCode("Address", "validation_required").
				PresentWithCode("Unit", "validation_required"),
		},
		{
			name: "invalid IP address",
			in: configureNetworkOptions{
				Interface: "eth0",
				Address:   []string{"192.168.0.256/512"},
				Unit:      "eth0.network",
			},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Address.0", "validation_invalid_cidr"),
		},
		{
			name: "invalid gateway address",
			in: configureNetworkOptions{
				Interface: "eth0",
				Address:   []string{"192.168.0.1/24"},
				Gateway:   "256.0.0.1",
				Unit:      "eth0.network",
			},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Gateway", "validation_is_ip"),
		},
		{
			name: "invalid DNS address",
			in: configureNetworkOptions{
				Interface: "eth0",
				Address:   []string{"192.168.0.1/24"},
				DNS:       []string{"1000.0.0.1"},
				Unit:      "eth0.network",
			},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("DNS.0", "validation_is_ip"),
		},
		{
			name: "valid DHCP config",
			in: configureNetworkOptions{
				Interface: "eth0",
				DHCP:      true,
				Unit:      "eth0.network",
			},
		},
		{
			name: "valid static config",
			in: configureNetworkOptions{
				Interface: "eth0",
				Address:   []string{"192.168.0.2/24"},
				Gateway:   "192.168.0.1",
				DNS:       []string{"192.168.0.2"},
				Unit:      "eth0.network",
			},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			err := tc.in.Validate()
			if tc.expError == nil {
				r.NoError(err)
			} else {
				r.Error(err)
				tc.expError.Match(t, err)
			}
		})
	}
}

func TestAll(t *testing.T) {
	r := require.New(t)

	tmp, err := os.MkdirTemp("", "")
	r.NoError(err)

	defer func() {
		err := os.RemoveAll(tmp)
		r.NoError(err)
	}()

	opts := paramsmap.ParamsMap{
		"interface": "eth0",
		"address":   []string{"192.168.0.2/24"},
		"gateway":   "192.168.0.1",
		"dns":       []string{"192.168.0.3"},
		"unit":      "eth0.network",
		"dhcp":      false,
	}

	ff := NewConfigureNetworkActionFactory(tmp)

	action, err := ff("network", opts)
	r.NoError(err)
	r.Equal("network", action.Name())
	r.Equal("network: configure eth0", action.Description())

	err = action.Execute(context.Background())
	r.NoError(err)

	expData, err := os.ReadFile("testdata/eth0.network")
	r.NoError(err)

	data, err := os.ReadFile(filepath.Join(tmp, "eth0.network"))
	r.NoError(err)
	r.Equal(string(expData), string(data))
}
