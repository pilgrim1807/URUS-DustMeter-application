package update

import (
	"context"
	"errors"
	"io"
	"io/ioutil"
	"os"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"urus.city/projects/hardware/common/go/exec"
	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/hardware/controller/pkg"
)

func (s *updateActionTestSuite) TestExecuteWithValidPackage() {
	s.dpkgM.On("CombinedOutput").Return([]byte(nil), nil).Once()
	s.validatorM.On("Validate", mock.AnythingOfType("*os.File"), mock.AnythingOfType("*os.File")).
		Run(func(args mock.Arguments) {
			fd := args.Get(0).(io.Reader)
			data, err := ioutil.ReadAll(fd)
			s.Require().NoError(err)
			s.Require().Equal("just a dummy to use in test instead of a real package", string(data))

			fd = args.Get(1).(io.Reader)
			data, err = ioutil.ReadAll(fd)
			s.Require().NoError(err)
			s.Require().Equal("just a dummy to use in test instead of a real signature", string(data))
		}).
		Return(nil).Once()

	ff := NewUpdateActionFactory("testdata", s.tmp, s.validatorM, s.newCommandMock())

	action, err := ff("udpate", s.options)
	s.Require().NoError(err)

	err = action.Execute(context.Background())
	s.Require().NoError(err)
}

func (s *updateActionTestSuite) TestExecuteWithInvalidPacakge() {
	s.validatorM.On("Validate", mock.AnythingOfType("*os.File"), mock.AnythingOfType("*os.File")).
		Return(errors.New("invalid signature")).Once()

	ff := NewUpdateActionFactory("testdata", s.tmp, s.validatorM, s.newCommandMock())

	action, err := ff("update", s.options)
	s.Require().NoError(err)

	err = action.Execute(context.Background())
	s.Require().ErrorContains(err, "failed to validate signature")
}

func (s *updateActionTestSuite) TestExecuteWithDpkgFailure() {
	s.dpkgM.On("CombinedOutput").Return([]byte(nil), errors.New("command failed"))
	s.validatorM.On("Validate", mock.AnythingOfType("*os.File"), mock.AnythingOfType("*os.File")).
		Return(nil).Once()

	ff := NewUpdateActionFactory("testdata", s.tmp, s.validatorM, s.newCommandMock())

	action, err := ff("update", s.options)
	s.Require().NoError(err)

	err = action.Execute(context.Background())
	s.Require().ErrorContains(err, "command failed")
}

func (s *updateActionTestSuite) TestInvalidOptions() {
	s.dpkgM.On("CombinedOutput").Return([]byte(nil), errors.New("command failed"))
	s.validatorM.On("Validate", mock.AnythingOfType("*os.File"), mock.AnythingOfType("*os.File")).
		Return(nil).Once()

	ff := NewUpdateActionFactory("testdata", s.tmp, s.validatorM, s.newCommandMock())

	_, err := ff("update", paramsmap.ParamsMap{
		"invalid": "option",
	})
	s.Require().ErrorContains(err, "failed to parse options")
}

func (s *updateActionTestSuite) TestMeta() {
	ff := NewUpdateActionFactory("testdata", s.tmp, s.validatorM, s.newCommandMock())

	action, err := ff("update", s.options)
	s.Require().NoError(err)
	s.Equal("update", action.Name())
	s.Equal("update: update package fake-pkg", action.Description())
}

type updateActionTestSuite struct {
	suite.Suite

	tmp        string
	options    paramsmap.ParamsMap
	dpkgM      *exec.Mock
	validatorM *pkg.SignatureValidatorMock
}

func (s *updateActionTestSuite) SetupTest() {
	var err error

	s.tmp, err = os.MkdirTemp("", "")
	s.Require().NoError(err)

	s.dpkgM = exec.NewMock()
	s.validatorM = pkg.NewSignatureValidatorMock()

	s.options = paramsmap.ParamsMap{
		"package":   "fake-pkg",
		"signature": "fake-pkg-sign",
	}
}

func (s *updateActionTestSuite) TeardownTest() {
	if len(s.tmp) > 0 {
		err := os.RemoveAll(s.tmp)
		s.Require().NoError(err)
	}

	s.dpkgM.AssertExpectations(s.T())
	s.validatorM.AssertExpectations(s.T())
}

func (s *updateActionTestSuite) newCommandMock() exec.NewCommandFn {
	return func(ctx context.Context, name string, args ...string) exec.Command {
		return s.dpkgM
	}
}
func TestUpdateActionTestSuite(t *testing.T) {
	suite.Run(t, &updateActionTestSuite{})
}
