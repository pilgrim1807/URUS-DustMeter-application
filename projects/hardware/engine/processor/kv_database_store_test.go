package processor

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/kv/nsdb"
	"urus.city/projects/hardware/kv/testutils/tmpdb"
)

func TestKVDatabaseStore(t *testing.T) {
	r := require.New(t)

	kvdb, cleanup, err := tmpdb.New()
	defer cleanup()
	r.NoError(err)

	// test it with a namespaced DB, because it wraps errors
	// and we need to make sure we handle the wrapped "not founds"
	// appropriately (there has been a bug with it once)
	ndb, err := nsdb.New(kvdb)
	r.NoError(err)

	store := NewKVDatabaseStore(ndb.Namespace([]byte("someNs")))

	_, found, err := store.Get("a")
	r.NoError(err)
	r.False(found)

	err = store.Put("a", []byte("123"), 30*time.Second)
	r.NoError(err)

	val, found, err := store.Get("a")
	r.NoError(err)
	r.True(found)
	r.Equal("123", string(val))
}
