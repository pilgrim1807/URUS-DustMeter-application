package buzzer

import "urus.city/projects/hardware/senders/mock"

var _ sysfs = (*sysfsMock)(nil)

type sysfsMock struct {
	mock.Mock
}

func newMock() *sysfsMock {
	return &sysfsMock{}
}

func (m *sysfsMock) WriteValue(path string, value string) error {
	args := m.Called(path, value)
	return args.Error(0)
}

func (m *sysfsMock) ReadValue(path string) (string, error) {
	args := m.Called(path)
	return args.String(0), args.Error(1)
}
