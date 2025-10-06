package inmem

import (
	"time"

	"urus.city/projects/hardware/engine/processor"
)

type inmemStore struct {
	data map[string][]byte
}

var _ processor.Store = (*inmemStore)(nil)

// New ...
func New() processor.Store {
	return &inmemStore{
		data: map[string][]byte{},
	}
}

func (s *inmemStore) Put(key string, data []byte, ttl time.Duration) error {
	s.data[key] = data
	return nil
}

func (s *inmemStore) Get(key string) ([]byte, bool, error) {
	bs, ok := s.data[key]

	return bs, ok, nil
}
