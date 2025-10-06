package blackhole

import (
	"time"

	"urus.city/projects/hardware/engine/processor"
)

type blackholeStore struct{}

var _ processor.Store = (*blackholeStore)(nil)

// New ...
func New() processor.Store {
	return &blackholeStore{}
}

func (s *blackholeStore) Put(string, []byte, time.Duration) error {
	return nil
}

func (s *blackholeStore) Get(string) ([]byte, bool, error) {
	return nil, false, nil
}
