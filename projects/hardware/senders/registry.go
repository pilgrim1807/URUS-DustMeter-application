package senders

import (
	"encoding/json"
	"sync"

	"github.com/pkg/errors"
)

var (
	registry = make(map[string]func(cfg json.RawMessage) (Sender, error))
	mutex    sync.Mutex
)

// Register ...
func Register(name string, constructor func(cfg json.RawMessage) (Sender, error)) {
	mutex.Lock()
	defer mutex.Unlock()

	registry[name] = constructor
}

// GetSenderByName ...
func GetSenderByName(name string) (func(cfg json.RawMessage) (Sender, error), error) {
	mutex.Lock()
	defer mutex.Unlock()

	initFn, ok := registry[name]
	if !ok {
		return nil, errors.Errorf("sender not found: `%s`", name)
	}
	return initFn, nil
}

// ListRegisteredSenders ...
func ListRegisteredSenders() (ss []string) {
	mutex.Lock()
	defer mutex.Unlock()

	for senderName := range registry {
		ss = append(ss, senderName)
	}
	return
}
