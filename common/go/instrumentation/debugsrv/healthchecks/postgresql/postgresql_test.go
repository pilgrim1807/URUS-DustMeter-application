package healthcheck

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestHealthCheck(t *testing.T) {
	r := require.New(t)
	m := &dbMock{}
	defer m.AssertExpectations(t)

	fn := NewPostgreSQLHealthCheck(m)

	m.On("Ping").Return(nil).Once()

	ok := fn()
	r.True(ok)

	m.On("Ping").Return(errors.New("blah")).Once()
	ok = fn()
	r.False(ok)
}

type dbMock struct {
	mock.Mock
}

func (m *dbMock) Ping() error {
	args := m.Called()
	return args.Error(0)
}
