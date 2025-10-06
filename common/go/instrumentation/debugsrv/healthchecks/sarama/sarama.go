package healthcheck

import (
	"github.com/Shopify/sarama"
)

// Client ...
type Client interface {
	Brokers() []*sarama.Broker
}

// NewSaramaHealthCheck ...
func NewSaramaHealthCheck(c Client) func() bool {
	return func() bool {
		return len(c.Brokers()) >= 1
	}
}
