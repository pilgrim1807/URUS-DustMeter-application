package processor

import "time"

type prefixedStore struct {
	prefix string
	inner  Store
}

var _ Store = (*prefixedStore)(nil)

func newPrefixedStore(inner Store, prefix string) *prefixedStore {
	return &prefixedStore{
		inner:  inner,
		prefix: prefix,
	}
}

func (s *prefixedStore) Get(key string) ([]byte, bool, error) {
	return s.inner.Get(s.mkKey(key))
}

func (s *prefixedStore) Put(key string, val []byte, ttl time.Duration) error {
	return s.inner.Put(s.mkKey(key), val, ttl)
}

func (s *prefixedStore) mkKey(k string) string {
	return s.prefix + "/" + k
}
