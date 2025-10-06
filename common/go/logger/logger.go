package logger

import (
	"encoding/json"
	"time"
)

// Logger interface
type Logger interface {
	Store(*Message)
	Close() error
}

// Message type
type Message struct {
	Timestamp time.Time       `json:"timestamp"`
	Body      json.RawMessage `json:"body"`
}

// Encode implements sarama.Encoder
func (m *Message) Encode() ([]byte, error) {
	return json.Marshal(m)
}

// Length imeplements sarama.Encoder
func (m *Message) Length() int {
	j, err := m.Encode()
	if err != nil {
		return 0
	}
	return len(j)
}
