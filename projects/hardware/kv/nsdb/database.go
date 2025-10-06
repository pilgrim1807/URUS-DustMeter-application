package nsdb

import (
	"sync"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/kv"
)

// Database allows to have multiple isolated namespaces on top of a single
// `kv.Database`. Nested namespaces are allowed.
// It keeps namespace index separately and stores only namespace IDs in
// the prefixes of the namespaced keys.
//
// NB: A namespace is not deleted automatically when it becomes empty (the last
// data record in it is deleted or expires). So if you want to avoid piling up
// of empty namespaces, please use the `CleanupEmptyNamespaces` and
// `ManageNamespaces` housekeeping methods.
//
// It creates the following layout in the underlying `kv.Database`:
//
// Index records' structure:
//
//	Key:   ['i' nsPathStep1(base64) ':' nsPathStep2(base64) ':' ... ]
//	Value: [ marshalled proto.NamespaceMeta ]
//
// Data records' structure:
//
//	Key:   [ 'd' nsID(uint64) userDefinedKey ]
//	Value: [ userDefinedValue ]
//
// Sequences are created in the underlying DB with names prefixed with
// concatenated namespace path:
//
//	[nsPathStep1(base64) ':' nsPathStep2(base64) ':' ... ':' userDefinedKey ]
type Database struct {
	kvdb  kv.Database
	nsSeq kv.Sequence

	nsCacheLock   *sync.Mutex
	nsCache       *immutableNSCacheMap
	nsCacheHits   uint64
	nsCacheMisses uint64
}

// New creates a new namespaced database on top of `kv.Database`.
// You must not use `kvdb` after passing it here if you don't want data
// collision/corruption.
func New(kvdb kv.Database) (*Database, error) {
	seq, err := kvdb.GetSequence(idSeqKey, 10)
	if err != nil {
		return nil, errors.Wrapf(err, "get sequence")
	}
	return &Database{
		kvdb:  kvdb,
		nsSeq: seq,

		nsCache:     newImmutableNSCacheMap(),
		nsCacheLock: &sync.Mutex{},
	}, nil
}

// Namespace creates a new namespace.
func (db *Database) Namespace(nsk kv.Key) *Namespace {
	return &Namespace{
		db:   db,
		path: []kv.Key{nsk},
	}
}

// ReleaseResources releases the inner sequence used for generating namespace
// IDs.
func (db *Database) ReleaseResources() error {
	err := db.nsSeq.Release()
	if err != nil {
		return errors.Wrapf(err, "release ns ID seq")
	}

	return nil
}

// withCacheUpdate does the following:
//
//  1. Locks the database-wise mutex.
//
//  2. Provides the transaction with a helper object for working with the NS cache.
//     It's initialized to have the current DB cache contents as the starting
//     point. During the transaction, various opertations can read/mutate the
//     cache via this object.
//
//  3. Calls the 'f' function and passes the cache helper to it.
//
//  4. If the transaction finishes successfully ('f' returns nil error), the
//     global DB cache (along with some cache stats) is updated (the updated
//     cache version is taken from the helper object). Otherwise (on a rollback)
//     the updated version is just thrown away.
//
//  5. Unlocks the database-wise mutex.
func (db *Database) withCacheUpdate(f func(nsCacheI) error) error {
	db.nsCacheLock.Lock()
	defer db.nsCacheLock.Unlock()

	nsCache := &nsCacheImpl{m: db.nsCache}

	err := f(nsCache)
	if err != nil {
		return err
	}

	db.nsCache = nsCache.m
	db.nsCacheHits += nsCache.hits
	db.nsCacheMisses += nsCache.misses

	return nil
}
