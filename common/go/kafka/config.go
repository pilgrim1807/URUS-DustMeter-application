package kafka

import (
	"github.com/Shopify/sarama"
)

// NewSaramaConfig creates a new Sarama config with reasonable defaults
func NewSaramaConfig() *sarama.Config {
	c := sarama.NewConfig()
	c.Version = sarama.V2_1_0_0
	return c
}
