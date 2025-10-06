package nsdb

import (
	"bytes"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/kv"
)

// ReadTransaction is a read-only transaction wrapper.
type ReadTransaction struct {
	ns      *Namespace
	inner   kv.ReadTransaction
	nsCache nsCacheI
}

var _ kv.ReadTransaction = (*ReadTransaction)(nil)

// Namespace is used to access keys from the current namespace's sub-namespaces.
func (tx *ReadTransaction) Namespace(nsk kv.Key) *ReadTransaction {
	return &ReadTransaction{
		ns:      tx.ns.Namespace(nsk),
		inner:   tx.inner,
		nsCache: tx.nsCache,
	}
}

// Get implements `kv.ReadTransaction`.
func (tx *ReadTransaction) Get(k kv.Key) (*kv.Entry, error) {
	meta, metaExists, err := tx.ns.getMeta(tx.inner, tx.nsCache)
	if err != nil {
		return nil, errors.Wrapf(err, "get meta")
	}
	if !metaExists {
		return nil, errors.Wrapf(kv.ErrNotFound, "namespace not found")
	}

	e, err := tx.inner.Get(prefixDataKey(meta, k))
	if err != nil {
		return nil, errors.Wrapf(err, "get inner")
	}

	eClone := *e
	eClone.Key, err = unprefixDataKey(eClone.Key)
	if err != nil {
		return nil, errors.Wrapf(err, "unprefix data key")
	}

	return &eClone, nil
}

// ScanFromPrefix implements `kv.ReadTransaction`.
func (tx *ReadTransaction) ScanFromPrefix(prefix kv.Key, iter kv.ScanIterator) error {
	meta, metaExists, err := tx.ns.getMeta(tx.inner, tx.nsCache)
	if err != nil {
		return errors.Wrapf(err, "get meta")
	}
	if !metaExists {
		return nil
	}

	startPrefix := prefixDataKey(meta, prefix)
	nsPref := prefixDataKey(meta, nil)

	err = tx.inner.ScanFromPrefix(
		startPrefix,
		kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
			if !bytes.HasPrefix(e.Key, nsPref) {
				return false, nil
			}

			eClone := *e

			eClone.Key, err = unprefixDataKey(e.Key)
			if err != nil {
				return false, errors.Wrapf(err, "unprefix data key")
			}

			return iter.HandleNext(&eClone)
		}),
	)
	if err != nil {
		return errors.Wrapf(err, "scan inner")
	}

	return nil
}

// RWTransaction is a read-write transaction wrapper.
type RWTransaction struct {
	ns      *Namespace
	inner   kv.RWTransaction
	nsCache nsCacheI
}

var _ kv.RWTransaction = (*RWTransaction)(nil)

// Namespace is used to access keys from the current namespace's sub-namespaces.
func (tx *RWTransaction) Namespace(nsk kv.Key) *RWTransaction {
	return &RWTransaction{
		ns:      tx.ns.Namespace(nsk),
		inner:   tx.inner,
		nsCache: tx.nsCache,
	}
}

// Set implements `kv.RWTransaction`.
func (tx *RWTransaction) Set(e *kv.Entry) error {
	meta, err := tx.ns.getOrCreateMeta(tx.inner, tx.nsCache)
	if err != nil {
		return errors.Wrapf(err, "get or create meta")
	}

	eClone := *e
	eClone.Key = prefixDataKey(meta, e.Key)

	return tx.inner.Set(&eClone)
}

// Delete implements `kv.RWTransaction`.
func (tx *RWTransaction) Delete(k kv.Key) error {
	meta, metaExists, err := tx.ns.getMeta(tx.inner, tx.nsCache)
	if err != nil {
		return errors.Wrapf(err, "get meta")
	}
	if !metaExists {
		return nil
	}

	err = tx.inner.Delete(prefixDataKey(meta, k))
	if err != nil {
		return errors.Wrapf(err, "delete inner")
	}

	return nil
}

// Get implements `kv.ReadTransaction`.
func (tx *RWTransaction) Get(k kv.Key) (*kv.Entry, error) {
	return (&ReadTransaction{ns: tx.ns, inner: tx.inner, nsCache: tx.nsCache}).Get(k)
}

// ScanFromPrefix implements `kv.ReadTransaction`.
func (tx *RWTransaction) ScanFromPrefix(prefix kv.Key, iter kv.ScanIterator) error {
	return (&ReadTransaction{ns: tx.ns, inner: tx.inner, nsCache: tx.nsCache}).ScanFromPrefix(prefix, iter)
}

// InnerTX is a hack to get the underlying RWTransaction which is needed
// to make sequences work on backends which actually need a TX (bbolt, sqlite)
// to get the next sequence value.
func (tx *RWTransaction) InnerTX() kv.RWTransaction {
	return tx.inner
}
