package vipnet

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
)

func TestValidate(t *testing.T) {
	type testCase struct {
		name     string
		in       vipnetConfig
		expError vtu.ErrorMatcher
	}

	tcs := []testCase{
		{
			name: "empty config",
			in:   vipnetConfig{},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Keyfile", "validation_required"),
		},
		{
			name: "valid options",
			in: vipnetConfig{
				Keyfile: "example.dat",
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

	var m mock.Mock
	defer m.AssertExpectations(t)

	ff := NewConfigureVipnetActionFactory(newTestCmdStub(&m), tmp)
	action, err := ff("vipnet", paramsmap.ParamsMap{
		"keyfile":  "testdata/fake.dat",
		"password": "derparol",
	})
	r.NoError(err)
	r.Equal("vipnet", action.Name())
	r.Equal("vipnet: configure vipnet using config from testdata/fake.dat", action.Description())

	// clean system
	m.On("exec", "vipnetclient", []string{"installkeys", "--no-start", "--no-autostart", "--psw", "derparol", "testdata/fake.dat"}).Once()
	err = action.Execute(context.Background())
	r.NoError(err)

	// old key exists
	err = os.MkdirAll(filepath.Join(tmp, "etc"), 0755)
	r.NoError(err)

	err = os.WriteFile(filepath.Join(tmp, "etc/user_info.json"), []byte{}, 0644)
	r.NoError(err)

	m.On("exec", "vipnetclient", []string{"deletekeys", "--skip-accept"}).Once()
	m.On("exec", "vipnetclient", []string{"installkeys", "--no-start", "--no-autostart", "--psw", "derparol", "testdata/fake.dat"}).Once()

	err = action.Execute(context.Background())
	r.NoError(err)
}

// newTestCmdStub makes stub which gonna run `go test -test.run=TestHelperVipnetClient` instead of the real vipnetclient
func newTestCmdStub(m *mock.Mock) func(ctx context.Context, name string, args ...string) *exec.Cmd {
	return func(ctx context.Context, name string, args ...string) *exec.Cmd {
		m.MethodCalled("exec", name, args)
		return exec.Command(os.Args[0], "-test.run=TestHelperVipnetClient")
	}
}

func TestHelperVinetClient(t *testing.T) {
	// I am a dummy test which compiled as a separate executable to
	// run instead of the real vipnetclient command.
	// And I am doing nothing at all.
	// Maybe I should check the command line arguments but
	// they are already checked by mock and I'm to lazy to
	// do the same thing here :)
}
