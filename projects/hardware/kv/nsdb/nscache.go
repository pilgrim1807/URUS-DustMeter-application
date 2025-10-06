package nsdb

import (
	"github.com/benbjohnson/immutable"

	"urus.city/projects/hardware/kv"
	nsproto "urus.city/projects/hardware/kv/nsdb/proto"
)

// it has string keys because there's a default hasher for that.
type immutableNSCacheMap = immutable.Map[string, *nsproto.NamespaceMeta]

func newImmutableNSCacheMap() *immutableNSCacheMap {
	return immutable.NewMap[string, *nsproto.NamespaceMeta](nil)
}

// nsCacheI interface exists for safety. It's passed to transactions to limit
// their abilities to do smth wrong with the cache.
type nsCacheI interface {
	Get(kv.Key) (*nsproto.NamespaceMeta, bool)
	Set(kv.Key, *nsproto.NamespaceMeta)
	Delete(kv.Key)
}

type nsCacheImpl struct {
	m      *immutableNSCacheMap
	hits   uint64
	misses uint64
}

func (c *nsCacheImpl) Get(k kv.Key) (*nsproto.NamespaceMeta, bool) {
	x, ok := c.m.Get(string(k))
	if ok {
		c.hits++
	} else {
		c.misses++
	}
	return x, ok
}

func (c *nsCacheImpl) Set(k kv.Key, v *nsproto.NamespaceMeta) {
	c.m = c.m.Set(string(k), v)
}

func (c *nsCacheImpl) Delete(k kv.Key) {
	c.m = c.m.Delete(string(k))
}
