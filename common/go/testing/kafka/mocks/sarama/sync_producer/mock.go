package sync_producer

import (
	"github.com/Shopify/sarama"
	"github.com/stretchr/testify/mock"
)

var _ (sarama.SyncProducer) = (*Mock)(nil)

// Mock ...
type Mock struct {
	mock.Mock
}

// New ...
func New() *Mock {
	return &Mock{}
}

// SendMessage ...
func (m *Mock) SendMessage(msg *sarama.ProducerMessage) (partition int32, offset int64, err error) {
	args := m.Called(msg)
	return args.Get(0).(int32), args.Get(1).(int64), args.Error(2)
}

// SendMessages ...
func (m *Mock) SendMessages(msgs []*sarama.ProducerMessage) error {
	args := m.Called(msgs)
	return args.Error(0)
}

// Close ...
func (m *Mock) Close() error {
	args := m.Called()
	return args.Error(0)
}
