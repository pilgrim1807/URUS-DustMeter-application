package bbolt

import (
	"github.com/pkg/errors"
	bboltdb "go.etcd.io/bbolt"

	"urus.city/projects/hardware/kv"
)

// CleanupExpiredRecords removes all TTL-expired records from the database.
func (db *Database) CleanupExpiredRecords() (int, error) {
	now := uint64(db.timeNow().Unix())

	numCleanedUP := 0
	err := db.db.Update(func(tx *bboltdb.Tx) error {
		ttlBuck := ttlBucket(tx)
		dataBuck := dataBucket(tx)

		c := ttlBuck.Cursor()

		toDeleteTTL := []kv.Key{}
		toDeleteData := []kv.Key{}
		for k, _ := c.First(); k != nil; k, _ = c.Next() {
			tk, err := unmarshalTTLKey(k)
			if err != nil {
				return errors.Wrapf(err, "unmarshal TTL key")
			}

			if tk.expiresAt > now {
				break
			}

			toDeleteTTL = append(toDeleteTTL, k)
			toDeleteData = append(toDeleteData, tk.dataKey)
		}

		for _, td := range toDeleteTTL {
			err := ttlBuck.Delete(td)
			if err != nil {
				return errors.Wrapf(err, "delete TTL record")
			}
		}

		for _, td := range toDeleteData {
			err := dataBuck.Delete(td)
			if err != nil {
				return errors.Wrapf(err, "delete data record")
			}
		}

		numCleanedUP = len(toDeleteData)

		return nil
	})

	return numCleanedUP, err
}
