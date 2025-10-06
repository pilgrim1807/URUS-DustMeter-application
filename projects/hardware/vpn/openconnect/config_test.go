package openconnect

import (
	"errors"
	"testing"

	"github.com/mitchellh/mapstructure"
	"github.com/stretchr/testify/require"
	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
)

func TestValidation(t *testing.T) {
	vtu.RunValidationTests(t, []vtu.TestCase{
		{
			Name: "empty config",
			In:   &Config{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Client", "validation_required").
				PresentWithCode("Protocol", "validation_required").
				PresentWithCode("Server", "validation_required"),
		},
		{
			Name: "invalid protocol",
			In: &Config{
				Client:   defaultOpenconnectPath,
				Protocol: "nonexistentvpn",
				Server:   "https://elsewhere.example.com",
			},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Protocol", "validation_in_invalid"),
		},
		{
			Name: "AnyConnect",
			In: &Config{
				Client:   defaultOpenconnectPath,
				Protocol: AnyConnect,
				Server:   "https://elsewhere.example.com",
			},
		},
		{
			Name: "Juniper",
			In: &Config{
				Client:   defaultOpenconnectPath,
				Protocol: JuniperNetworkConnect,
				Server:   "https://elsewhere.example.com",
			},
		},
		{
			Name: "GP",
			In: &Config{
				Client:   defaultOpenconnectPath,
				Protocol: GlobalProtect,
				Server:   "https://elsewhere.example.com",
			},
		},
		{
			Name: "Pulse",
			In: &Config{
				Client:   defaultOpenconnectPath,
				Protocol: PulseConnect,
				Server:   "https://elsewhere.example.com",
			},
		},
	})
}

func TestTags(t *testing.T) {
	cases := []struct {
		name   string
		in     Config
		expOut map[string]any
	}{
		{
			name: "only required params",
			in: Config{
				Client:   defaultOpenconnectPath,
				Protocol: AnyConnect,
				Server:   "vpn.example.com",
			},
			expOut: map[string]any{
				"client":   "/usr/sbin/openconnect",
				"protocol": AnyConnect,
				"server":   "vpn.example.com",
			},
		},
		{
			name: "everything else",
			in: Config{
				Client:            defaultOpenconnectPath,
				Protocol:          AnyConnect,
				Server:            "vpn.example.com",
				User:              "testuser",
				Password:          "secret",
				AuthGroup:         "testgrp",
				FormEntries:       []string{"login:user=test", "login:password=secret"},
				SSLCertificate:    "client-cert.pem",
				SSLKey:            "client-key.pem",
				UserGroup:         "somegroup",
				ServerFingerprint: "something random",
				NoCertCheck:       true,
				NoSystemTrust:     true,
				CAFile:            "ca.pem",
				ProxyURL:          "https://proxy.example.com",
				ProxyAuthMethods:  []string{"digest", "basic"},
				ReconnectTimeout:  30,
			},
			expOut: map[string]any{
				"client":            "/usr/sbin/openconnect",
				"protocol":          AnyConnect,
				"server":            "vpn.example.com",
				"user":              "testuser",
				"passwd-on-stdin":   "secret",
				"authgroup":         "testgrp",
				"form-entry":        []string{"login:user=test", "login:password=secret"},
				"certificate":       "client-cert.pem",
				"sslkey":            "client-key.pem",
				"usergroup":         "somegroup",
				"servercert":        "something random",
				"no-cert-check":     true,
				"no-system-trust":   true,
				"cafile":            "ca.pem",
				"proxy":             "https://proxy.example.com",
				"proxy-auth":        []string{"digest", "basic"},
				"reconnect-timeout": 30,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			out := make(map[string]any)
			err := mapstructure.Decode(&tc.in, &out)
			r.NoError(err)
			r.Equal(tc.expOut, out)
		})
	}
}

func TestAsCommandLineParams(t *testing.T) {
	cases := []struct {
		name     string
		in       Config
		expOut   []string
		expError error
	}{
		{
			name:     "empty config",
			in:       Config{},
			expError: errors.New("invalid config"),
		},
		{
			name: "only required fields",
			in: Config{
				Client:   defaultOpenconnectPath,
				Protocol: AnyConnect,
				Server:   "vpn.example.com",
			},
			expOut: []string{
				"--non-inter",
				"--protocol", "anyconnect",
				"vpn.example.com",
			},
		},
		{
			name: "everything",
			in: Config{
				Client:            defaultOpenconnectPath,
				Protocol:          AnyConnect,
				Server:            "vpn.example.com",
				User:              "testuser",
				Password:          "secret",
				AuthGroup:         "testgrp",
				FormEntries:       []string{"login:user=test", "login:password=secret"},
				SSLCertificate:    "client-cert.pem",
				SSLKey:            "client-key.pem",
				UserGroup:         "somegroup",
				ServerFingerprint: "something random",
				NoCertCheck:       true,
				NoSystemTrust:     true,
				CAFile:            "ca.pem",
				ProxyURL:          "https://proxy.example.com",
				ProxyAuthMethods:  []string{"digest", "basic"},
				ReconnectTimeout:  30,
			},
			expOut: []string{
				"--non-inter",
				"--authgroup", "testgrp",
				"--cafile", "ca.pem",
				"--certificate", "client-cert.pem",
				"--form-entry", "login:user=test",
				"--form-entry", "login:password=secret",
				"--no-cert-check",
				"--no-system-trust",
				"--passwd-on-stdin",
				"--protocol", "anyconnect",
				"--proxy", "https://proxy.example.com",
				"--proxy-auth", "digest,basic",
				"--reconnect-timeout", "30",
				"--servercert", "something random",
				"--sslkey", "client-key.pem",
				"--user", "testuser",
				"--usergroup", "somegroup",
				"vpn.example.com",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			out, err := tc.in.CommandLineArgs()
			if tc.expError == nil {
				r.NoError(err)
				r.Equal(tc.expOut, out)
				return
			}
			r.ErrorContains(err, tc.expError.Error())
		})
	}
}

func TestNewConfig(t *testing.T) {
	r := require.New(t)
	cfg := NewConfig()
	r.Equal(Config{
		Client:   defaultOpenconnectPath,
		Protocol: AnyConnect,
	}, cfg)
}
