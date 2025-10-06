package nsdb

import (
	"github.com/pkg/errors"

	"urus.city/projects/hardware/kv"
	nsproto "urus.city/projects/hardware/kv/nsdb/proto"
)

// Namespace represents an isolated part of `kv.Database`.
// Though it implements `kv.Database` interface, it's not recommended
// to create new `nsdb.Database`s on top of it.
// For nesting purposes use the `Namespace` method on it.
type Namespace struct {
	db   *Database
	path path
}

var _ kv.Database = (*Namespace)(nil)

// Namespace creates a new subnamespace.
func (ns *Namespace) Namespace(nsk kv.Key) *Namespace {
	return &Namespace{
		db:   ns.db,
		path: ns.path.Append(nsk),
	}
}

// Update implements `kv.Database`.
func (ns *Namespace) Update(fn func(kv.RWTransaction) error) error {
	return ns.MultiUpdate(func(tx *RWTransaction) error {
		return fn(tx)
	})
}

// MultiUpdate executes a read-write multitransaction (a transaction in which
// you can access keys from the current namespace or its sub-namespaces).
func (ns *Namespace) MultiUpdate(fn func(*RWTransaction) error) error {
	return ns.db.withCacheUpdate(func(nsCache nsCacheI) error {
		return ns.db.kvdb.Update(func(innerTx kv.RWTransaction) error {
			return fn(&RWTransaction{
				ns:      ns,
				inner:   innerTx,
				nsCache: nsCache,
			})
		})
	})
}

// View implements `kv.Database`.
func (ns *Namespace) View(fn func(kv.ReadTransaction) error) error {
	return ns.MultiView(func(tx *ReadTransaction) error {
		return fn(tx)
	})
}

// MultiView executes a read-only multitransaction (a transaction in which
// you can access keys from the current namespace or its sub-namespaces).
func (ns *Namespace) MultiView(fn func(*ReadTransaction) error) error {
	return ns.db.withCacheUpdate(func(nsCache nsCacheI) error {
		return ns.db.kvdb.View(func(innerTx kv.ReadTransaction) error {
			return fn(&ReadTransaction{
				ns:      ns,
				inner:   innerTx,
				nsCache: nsCache,
			})
		})
	})
}

// GetSequence implements `kv.Database`.
func (ns *Namespace) GetSequence(k kv.Key, bandwidth int) (kv.Sequence, error) {
	return ns.db.kvdb.GetSequence(ns.getSequenceName(k), bandwidth)
}

func (ns *Namespace) getSequenceName(k kv.Key) []byte {
	return marshalPath(ns.path.Append(k))
}

func (ns *Namespace) getMeta(tx kv.ReadTransaction, nsCache nsCacheI) (*nsproto.NamespaceMeta, bool, error) {
	pathBytes := marshalPath(ns.path)

	cachedMeta, inCache := nsCache.Get(pathBytes)
	if inCache {
		return cachedMeta, true, nil
	}

	meta, metaExists, err := ns.getMetaForPath(tx, pathBytes)

	if metaExists {
		nsCache.Set(pathBytes, meta)
	}

	return meta, metaExists, err
}

func (ns *Namespace) getOrCreateMeta(tx kv.RWTransaction, nsCache nsCacheI) (*nsproto.NamespaceMeta, error) {
	pathBytes := marshalPath(ns.path)

	cachedMeta, inCache := nsCache.Get(pathBytes)
	if inCache {
		return cachedMeta, nil
	}

	meta, metaExists, err := ns.getMetaForPath(tx, pathBytes)
	if err != nil {
		return nil, errors.Wrapf(err, "get meta")
	}

	if !metaExists {
		// create it
		nextSeq, err := ns.db.nsSeq.Next(tx)
		if err != nil {
			return nil, errors.Wrapf(err, "get next ns ID")
		}

		meta = &nsproto.NamespaceMeta{
			Id: nextSeq,
		}

		err = ns.storeMetaForPath(tx, pathBytes, meta)
		if err != nil {
			return nil, errors.Wrapf(err, "store meta")
		}
	}

	nsCache.Set(pathBytes, meta)

	return meta, nil
}

func (ns *Namespace) getMetaForPath(
	tx kv.ReadTransaction,
	pathBytes []byte,
) (*nsproto.NamespaceMeta, bool, error) {
	e, err := tx.Get(prefixIndexKey(pathBytes))
	if err != nil {
		if errors.Is(err, kv.ErrNotFound) {
			return nil, false, nil
		}

		return nil, false, errors.Wrapf(err, "get meta record")
	}

	meta, err := unmarshalMeta(e.Value)
	if err != nil {
		return nil, false, errors.Wrapf(err, "unmarshal meta")
	}

	return meta, true, nil
}

func (ns *Namespace) storeMetaForPath(
	tx kv.RWTransaction,
	pathBytes []byte,
	meta *nsproto.NamespaceMeta,
) error {
	bs, err := marshalMeta(meta)
	if err != nil {
		return errors.Wrapf(err, "marshal meta")
	}

	err = tx.Set(kv.NewEntry(prefixIndexKey(pathBytes), bs))
	if err != nil {
		return errors.Wrapf(err, "store meta record")
	}

	return nil
}
