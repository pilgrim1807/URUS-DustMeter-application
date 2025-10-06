package openconnect

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/common/go/types/paramsmap"
)

func TestAll(t *testing.T) {
	cases := []struct {
		name     string
		conf     string
		expFiles []string
	}{
		{
			name: "with ssl certs",
			conf: "with_certs.yaml",
			expFiles: []string{
				"openconnect/openconnect.yaml",
				"openconnect/ca.pem",
				"openconnect/client-crt.pem",
				"openconnect/client-key.pem",
			},
		},
		{
			name: "without ssl certs",
			conf: "without_certs.yaml",
			expFiles: []string{
				"openconnect/openconnect.yaml",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			tmp, err := os.MkdirTemp("", "")
			r.NoError(err)

			defer func() {
				err := os.RemoveAll(tmp)
				r.NoError(err)
			}()

			opts := paramsmap.ParamsMap{
				"config": tc.conf,
			}

			ff := NewConfigureOpenConnectVPNActionFactory("testdata", filepath.Join(tmp, "openconnect/openconnect.yaml"))
			action, err := ff("openconnect", opts)
			r.NoError(err)
			r.Equal("openconnect", action.Name())
			r.Equal(
				fmt.Sprintf("openconnect: configure openconnect client using config testdata/%s", tc.conf),
				action.Description(),
			)

			err = action.Execute(context.Background())
			r.NoError(err)

			for _, filename := range tc.expFiles {
				r.FileExists(filepath.Join(tmp, filename))
			}
		})
	}
}
