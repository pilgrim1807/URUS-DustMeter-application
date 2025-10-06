package nsdb

import (
	"github.com/pkg/errors"

	"urus.city/projects/hardware/kv"
)

// CopyStats contains the stats returned by the CopyTo() method.
type CopyStats struct {
	// NumNamespaces is the number of namespaces copied.
	NumNamespaces int
	// NumDataEntries is the number of data entries copied.
	NumDataEntries int
}

// CopyTo copies namespaces and data entries to another database.
// The `batchSize` parameter controls how many data entries go to a single
// write transaction in the destination database.
// TTL info is preserved.
//
// NB: It doesn't copy sequences!
func (db *Database) CopyTo(dbDst *Database, batchSize int) (*CopyStats, error) {
	nss, err := db.listNamespaces()
	if err != nil {
		return nil, errors.Wrapf(err, "list namespaces")
	}

	stats := &CopyStats{}

	// for each src namespace, copy its data entries to a corresponding
	// dst namespace
	for _, nsInfo := range nss {
		nsSrc := &Namespace{
			db:   db,
			path: nsInfo.path,
		}

		nsDst := &Namespace{
			db:   dbDst,
			path: nsInfo.path,
		}

		buf := make([]*kv.Entry, 0, batchSize)

		flushBuf := func() error {
			if len(buf) == 0 {
				return nil
			}

			err := nsDst.Update(func(insertTx kv.RWTransaction) error {
				for _, e := range buf {
					err := insertTx.Set(e)
					if err != nil {
						return errors.Wrapf(err, "dst set")
					}
				}

				return nil
			})
			if err != nil {
				return errors.Wrapf(err, "dst update")
			}

			buf = make([]*kv.Entry, 0, batchSize)

			return nil
		}

		err := nsSrc.View(func(readTx kv.ReadTransaction) error {
			err := readTx.ScanFromPrefix(nil, kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
				buf = append(buf, e)

				if len(buf) >= batchSize {
					err := flushBuf()
					if err != nil {
						return false, errors.Wrapf(err, "flush buf")
					}
				}

				stats.NumDataEntries++

				return true, nil
			}))
			if err != nil {
				return errors.Wrapf(err, "scan from prefix")
			}

			// don't forget to flush the buf, there can still be some entries
			// remaining
			err = flushBuf()
			if err != nil {
				return errors.Wrapf(err, "flush buf final")
			}

			stats.NumNamespaces++

			return nil
		})
		if err != nil {
			return nil, errors.Wrapf(err, "src view")
		}
	}

	return stats, nil
}
