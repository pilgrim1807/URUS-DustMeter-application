package nsdb

import (
	"bytes"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/kv"
)

// CleanupEmptyNamespaces removes namespaces which don't have data records.
func (db *Database) CleanupEmptyNamespaces() (int, error) {
	num := 0
	err := db.withCacheUpdate(func(nsCache nsCacheI) error {
		var err error
		num, err = db.cleanupEmptyNamespaces(nsCache)
		return err
	})

	return num, err
}

func (db *Database) cleanupEmptyNamespaces(nsCache nsCacheI) (int, error) {
	numCleanedUP := 0
	err := db.kvdb.Update(func(tx kv.RWTransaction) error {
		toDelete := []kv.Key{}

		idxPref := singleB(recordKindIndex)
		err := tx.ScanFromPrefix(idxPref, kv.ScanIteratorFunc(func(idxE *kv.Entry) (bool, error) {
			if !bytes.HasPrefix(idxE.Key, idxPref) {
				return false, nil
			}

			meta, err := unmarshalMeta(idxE.Value)
			if err != nil {
				return false, errors.Wrapf(err, "unmarshal meta")
			}

			hasRecords := false
			nsPref := prefixDataKey(meta, nil)
			err = tx.ScanFromPrefix(nsPref, kv.ScanIteratorFunc(func(dataE *kv.Entry) (bool, error) {
				if !bytes.HasPrefix(dataE.Key, nsPref) {
					return false, nil
				}

				hasRecords = true
				return false, nil
			}))
			if err != nil {
				return false, errors.Wrapf(err, "scan ns data")
			}

			if !hasRecords {
				pathBytes := idxE.Key[1:]
				nsCache.Delete(pathBytes)

				toDelete = append(toDelete, idxE.Key)
			}

			return true, nil
		}))
		if err != nil {
			return errors.Wrapf(err, "scan ns meta")
		}

		for _, td := range toDelete {
			err := tx.Delete(td)
			if err != nil {
				return errors.Wrapf(err, "delete ns index record")
			}
		}

		numCleanedUP = len(toDelete)

		return nil
	})

	return numCleanedUP, errors.Wrapf(err, "update transaction")
}
