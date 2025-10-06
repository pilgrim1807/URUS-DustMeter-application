package dpkg

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/exec"
	"urus.city/projects/hardware/controller/pkg"
)

func TestDebianPackageAll(t *testing.T) {
	r := require.New(t)

	dpkgM := exec.NewMock()
	dpkgM.On("CombinedOutput").Return([]byte(nil), nil).Once()
	defer dpkgM.AssertExpectations(t)

	validatorM := pkg.NewSignatureValidatorMock()
	validatorM.On("Validate", mock.AnythingOfType("*os.File"), mock.AnythingOfType("*os.File")).Return(nil).Once()
	defer validatorM.AssertExpectations(t)

	cfg := Config{
		Filename:       "testdata/testpkg_1.2.3_all.deb",
		Signature:      "testdata/testpkg_1.2.3_all.deb.sign",
		Validator:      validatorM,
		CommandFactory: newTestCmdFactory(dpkgM, r),
	}

	dpkg := New(cfg)

	err := dpkg.Validate()
	r.NoError(err)

	version, err := dpkg.Version()
	r.NoError(err)
	r.Equal(version, "1.2.3")

	err = dpkg.Install(context.Background())
	r.NoError(err)
}

func newTestCmdFactory(m *exec.Mock, r *require.Assertions) exec.NewCommandFn {
	return func(ctx context.Context, name string, args ...string) exec.Command {
		r.Equal(name, "/usr/bin/dpkg")
		r.Equal([]string{
			"-i",
			"testdata/testpkg_1.2.3_all.deb",
		}, args)

		return m
	}
}
