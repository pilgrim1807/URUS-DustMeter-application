package controller

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/paramsmap"
)

func TestAll(t *testing.T) {
	cases := []struct {
		name   string
		conf   string
		expErr error
	}{
		{
			name: "a-ok",
			conf: "valid_config.yaml",
		},
		{
			name:   "empty config",
			conf:   "empty_config.yaml",
			expErr: errors.New("validate:"),
		},
		{
			name:   "invalid yaml",
			conf:   "invalid_yaml.yaml",
			expErr: errors.New("parse config: parse:"),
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

			dst := filepath.Join(tmp, "controller.yaml")
			ff := NewInstallConfigActionFactory("testdata", dst)
			action, err := ff("controller_config", opts)
			r.NoError(err)
			r.Equal("controller_config", action.Name())
			r.Equal(
				"controller_config: install controller configuration",
				action.Description(),
			)

			err = action.Execute(context.Background())
			if tc.expErr != nil {
				r.ErrorContains(err, tc.expErr.Error())
				return
			}

			r.NoError(err)
			r.FileExists(dst)
		})
	}
}
