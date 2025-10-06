package registry

import (
	"sync"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/senders/http/schemata"
)

var (
	mutex    sync.Mutex
	registry = schemata.Schema{}
)

// New retrieves SchemaConstructor instance for particular schema from registry
func New(name string) (schemata.SchemaConstructor, error) {
	mutex.Lock()
	defer mutex.Unlock()

	if sc, ok := registry[name]; ok {
		return sc, nil
	}
	return nil, errors.Errorf("unexpected schema name: `%s`", name)
}

// Register the new schema in schemata registry
func Register(name string, sc schemata.SchemaConstructor) {
	mutex.Lock()
	defer mutex.Unlock()

	registry[name] = sc
}
