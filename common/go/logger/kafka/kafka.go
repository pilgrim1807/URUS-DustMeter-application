package kafka

import (
	"log"
	"time"

	"github.com/Shopify/sarama"

	kafkac "urus.city/common/go/kafka"
	"urus.city/common/go/logger"
)

var _ logger.Logger = (*KafkaLogger)(nil)

// KafkaLogger type
type KafkaLogger struct {
	producer sarama.AsyncProducer
	topic    string
}

// New method creates new KafkaLogger instance
func New(brokers []string, topic string) (*KafkaLogger, error) {
	cfg := kafkac.NewSaramaConfig()
	cfg.ClientID = "kafka_logger"
	cfg.Producer.Retry.Backoff = 30 * time.Second
	cfg.Producer.Return.Successes = false
	cfg.Producer.Return.Errors = false
	cfg.Producer.Flush.Frequency = 500 * time.Millisecond
	cfg.Producer.RequiredAcks = sarama.WaitForLocal

	producer, err := sarama.NewAsyncProducer(brokers, cfg)
	if err != nil {
		return nil, err
	}

	return &KafkaLogger{
		producer: producer,
		topic:    topic,
	}, nil
}

// Store method stores log message to the storage
func (l *KafkaLogger) Store(msg *logger.Message) {
	saramaMessage := &sarama.ProducerMessage{
		Topic:     l.topic,
		Timestamp: msg.Timestamp,
		Value:     msg,
	}
	select {
	case l.producer.Input() <- saramaMessage:
		break
	case <-time.After(1 * time.Second):
		log.Printf("Error logging data to kafka. Timeout received.")
	}
}

// Close serves to close descriptors on logger
func (l *KafkaLogger) Close() error {
	return l.producer.Close()
}
