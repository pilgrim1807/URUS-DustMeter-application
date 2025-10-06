package healthcheck

import (
	"testing"

	"github.com/Shopify/sarama"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestHealthCheck(t *testing.T) {
	r := require.New(t)
	m := &clientMock{}
	defer m.AssertExpectations(t)

	fn := NewSaramaHealthCheck(m)

	m.On("Brokers").Return([]*sarama.Broker{{}}).Once()

	ok := fn()
	r.True(ok)

	m.On("Brokers").Return([]*sarama.Broker{}).Once()
	ok = fn()
	r.False(ok)
}

type clientMock struct {
	mock.Mock
}

func (m *clientMock) Brokers() []*sarama.Broker {
	args := m.Called()
	return args.Get(0).([]*sarama.Broker)
}
