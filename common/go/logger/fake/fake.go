package fake

import (
	"sync"

	"urus.city/common/go/logger"
)

var _ logger.Logger = (*FakeLogger)(nil)

// FakeLogger type
type FakeLogger struct {
	messages []*logger.Message
	mutex    *sync.Mutex
}

// New returns new *FakeLogger instance
func New() *FakeLogger {
	return &FakeLogger{
		mutex: &sync.Mutex{},
	}
}

// Store stores *Message to fake storage
func (f *FakeLogger) Store(msg *logger.Message) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.messages = append(f.messages, msg)
}

// Close closes *FakeLogger
func (f *FakeLogger) Close() error {
	return nil
}

// Messages returns all of the messages stored to fake logger
func (f *FakeLogger) Messages() []*logger.Message {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.messages
}
