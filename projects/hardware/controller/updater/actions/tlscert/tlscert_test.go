package tlscert

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
)

func TestAll(t *testing.T) {
	cases := []struct {
		name             string
		cert             string
		key              string
		expValidationErr vtu.ErrorMatcher
		expErr           error
	}{
		{
			name: "signed with ca",
			cert: "testdata/ca_signed.crt",
			key:  "testdata/ca_signed.key",
		},
		{
			name: "self signed",
			cert: "testdata/self_signed.crt",
			key:  "testdata/self_signed.key",
		},
		{
			name:   "wrong key",
			cert:   "testdata/self_signed.crt",
			key:    "testdata/ca_signed.key",
			expErr: errors.New("failed to parse certificate files"),
		},
		{
			name: "missing cert",
			key:  "testdata/ca_signed.key",
			expValidationErr: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Certificate", "validation_required"),
		},
		{
			name: "missing key",
			cert: "testdata/ca_signed.crt",
			expValidationErr: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Key", "validation_required"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			tmp, err := os.MkdirTemp("", "")
			r.NoError(err)

			defer os.RemoveAll(tmp)

			fact := NewInstallTLSCertificateActionFactory(
				filepath.Join(tmp, "server.crt"),
				filepath.Join(tmp, "server.key"),
			)

			action, err := fact("test", paramsmap.ParamsMap{
				"Certificate": tc.cert,
				"Key":         tc.key,
			})
			if tc.expValidationErr == nil {
				r.NoError(err)
			} else {
				r.Error(err)
				tc.expValidationErr.Match(t, errors.Cause(err))
				return
			}

			err = action.Execute(context.Background())
			if tc.expErr == nil {
				r.NoError(err)
				r.FileExists(filepath.Join(tmp, "server.crt"))
				r.FileExists(filepath.Join(tmp, "server.key"))
			} else {
				r.ErrorContains(err, tc.expErr.Error())
			}
		})
	}
}
