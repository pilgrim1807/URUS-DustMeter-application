package wrapper

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/vpn/openconnect"
)

func TestFromYAMLFile(t *testing.T) {
	cases := []struct {
		name      string
		conf      string
		expConfig openconnect.Config
		expErr    error
	}{
		{
			name: "valid config",
			conf: "./testdata/valid_conf.yaml",
			expConfig: openconnect.Config{
				Client:    "/usr/sbin/openconnect",
				Protocol:  openconnect.AnyConnect,
				Server:    "10.0.0.1:4443",
				User:      "testuser",
				Password:  "secret",
				AuthGroup: "users",
				FormEntries: []string{
					"testform:testfield=testval",
				},
				CAFile:            "testdata/ca.pem",
				SSLCertificate:    "testdata/client-crt.pem",
				SSLKey:            "testdata/client-key.pem",
				UserGroup:         "testgroup",
				ServerFingerprint: "pin-sha256:sjkt0T6LEK34plKdRTY0AcjBua9qWyFJ0JaJ46DS63c=",
				NoCertCheck:       true,
				NoSystemTrust:     true,
				ProxyURL:          "http://proxy.example.com",
				ProxyAuthMethods: []string{
					"digest", "basic",
				},
				ReconnectTimeout: 10,
			},
		},
		{
			name:   "config not exists",
			conf:   "./nosuchfile",
			expErr: errors.New("parse yaml file"),
		},
		{
			name:   "invalid config",
			conf:   "./testdata/invalid_conf.yaml",
			expErr: errors.New("invalid config"),
		},
		{
			name:   "invalid yaml",
			conf:   "./testdata/invalid_yaml.yaml",
			expErr: errors.New("parse yaml file"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			cfg, err := FromYAMLFile(tc.conf)
			if tc.expErr == nil {
				r.NoError(err)
				r.Equal(tc.expConfig, cfg)
				return
			}

			r.ErrorContains(err, tc.expErr.Error())
		})
	}
}
