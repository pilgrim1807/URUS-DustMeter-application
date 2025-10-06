package svc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/controller/updater/actions"
	actionsMock "urus.city/projects/hardware/controller/updater/actions/mock"
	"urus.city/projects/hardware/wirenboard/gpio"
)

func TestRun(t *testing.T) {
	r := require.New(t)

	parserM := newParserMock()
	defer parserM.AssertExpectations(t)

	btnM := gpio.NewEventHandlerMock()
	defer btnM.AssertExpectations(t)

	action1M := actionsMock.New()
	defer action1M.AssertExpectations(t)

	action2M := actionsMock.New()
	defer action2M.AssertExpectations(t)

	actionsM := []actions.Action{
		action1M,
		action2M,
	}

	parserM.On("ParseYAMLFromFile", "config.yaml").Return(actionsM, nil)
	btnM.On("Wait").Return(1, nil).Once()
	action1M.On("Execute").Return(nil).Once()
	action2M.On("Execute").Return(nil).Once()

	svc := New("config.yaml", parserM, btnM)
	err := svc.Run(context.Background())
	r.NoError(err)
}

type parserMock struct {
	mock.Mock
}

func newParserMock() *parserMock {
	return &parserMock{}
}

func (m *parserMock) ParseYAMLFromFile(filename string) ([]actions.Action, error) {
	args := m.Called(filename)
	return args.Get(0).([]actions.Action), args.Error(1)
}
