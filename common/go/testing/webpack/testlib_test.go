package webpack

import (
	"testing"

	"github.com/stretchr/testify/mock"

	"urus.city/common/bazel/data"
)

func TestPositive(t *testing.T) {
	var positivePath = data.MustPath("common/go/testing/webpack/testdata/positive")

	m := &asserterMock{}
	defer m.AssertExpectations(t)

	m.On("NoError").Return(true).Times(3)
	m.On("Equal", []ArtefactShouldExist{
		ArtefactShouldExist{"file", "txt"},
	}, []ArtefactShouldExist{
		ArtefactShouldExist{"file", "txt"},
	}).Return(true).Times(1)
	m.On("Equal", []string{
		"static.txt",
	}, []string{
		"static.txt",
	}).Return(true).Times(1)

	AssertHashedArtefacts(
		m,
		[]ArtefactShouldExist{
			ArtefactShouldExist{"file", "txt"},
		},
		positivePath,
	)
	AssertStaticArtefacts(
		m,
		[]string{
			"static.txt",
		},
		positivePath,
	)
}

func TestNegative(t *testing.T) {
	var negativePath = data.MustPath("common/go/testing/webpack/testdata/negative")

	m := &asserterMock{}
	defer m.AssertExpectations(t)

	m.On("NoError").Return(true).Times(3)
	m.On("Equal", []ArtefactShouldExist{
		ArtefactShouldExist{"file", "txt"},
	}, []ArtefactShouldExist{}).Return(true).Times(1)
	m.On("Equal", []string{
		"static.txt",
	}, []string{}).Return(true).Times(1)

	AssertHashedArtefacts(
		m,
		[]ArtefactShouldExist{
			ArtefactShouldExist{"file", "txt"},
		},
		negativePath,
	)
	AssertStaticArtefacts(
		m,
		[]string{
			"static.txt",
		},
		negativePath,
	)
}

type asserterMock struct {
	mock.Mock
}

func (m *asserterMock) NoError(err error, msgAndArgs ...interface{}) bool {
	args := m.Called()
	return args.Get(0).(bool)
}

func (m *asserterMock) Equal(expected interface{}, actual interface{}, msgAndArgs ...interface{}) bool {
	args := m.Called(expected, actual)
	return args.Get(0).(bool)
}
