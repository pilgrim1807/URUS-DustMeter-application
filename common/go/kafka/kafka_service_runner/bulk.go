package kafka_service_runner

import (
	"github.com/Shopify/sarama"
)

type bulk struct {
	size int
	msgs []*sarama.ConsumerMessage
}

func newBulk(size int) *bulk {
	return &bulk{
		size: size,
		msgs: make([]*sarama.ConsumerMessage, 0, size),
	}
}

func (b *bulk) push(m *sarama.ConsumerMessage) ([]*sarama.ConsumerMessage, bool) {
	b.msgs = append(b.msgs, m)
	if len(b.msgs) == b.size {
		return b.flush(), true
	}
	return nil, false
}

func (b *bulk) flush() []*sarama.ConsumerMessage {
	// FIXME: reuse
	msgs := b.msgs
	b.msgs = make([]*sarama.ConsumerMessage, 0, b.size)
	return msgs
}
