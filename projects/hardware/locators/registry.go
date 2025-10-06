package locators

import (
	"encoding/json"
	"sync"

	"github.com/pkg/errors"
)

var (
	registry = make(map[string]func(cfg json.RawMessage) (Locator, error))
	mutex    sync.Mutex
)

// Register ...
func Register(name string, constructor func(cfg json.RawMessage) (Locator, error)) {
	mutex.Lock()
	defer mutex.Unlock()

	registry[name] = constructor
}

// GetLocatorByName ...
func GetLocatorByName(name string) (func(cfg json.RawMessage) (Locator, error), error) {
	mutex.Lock()
	defer mutex.Unlock()

	initFn, ok := registry[name]
	if !ok {
		return nil, errors.Errorf("locator not found: `%s`", name)
	}
	return initFn, nil
}

// ListRegisteredLocators ...
func ListRegisteredLocators() (ss []string) {
	mutex.Lock()
	defer mutex.Unlock()

	for locatorName := range registry {
		ss = append(ss, locatorName)
	}
	return
}
