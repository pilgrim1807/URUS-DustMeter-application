package bbolt

import (
	"fmt"

	"github.com/pkg/errors"
	bboltdb "go.etcd.io/bbolt"
)

// StatsString returns some randomly formatted string containing stats about
// the DB. It includes key/value sizes, some internal bbolt stats and more.
//
// NB: it's a very slow operation. Use for debug purposes only!
func (db *Database) StatsString(fileSize int64) (string, error) {
	dataEntriesNum := 0
	dataEntriesExpNum := 0
	dataKeysSizeBytes := 0
	dataValuesSizeBytes := 0

	ttlEntriesNum := 0
	ttlKeysSizeBytes := 0
	ttlValuesSizeBytes := 0

	dbSizeTx := int64(0)

	err := db.db.View(func(tx *bboltdb.Tx) error {
		dbSizeTx = tx.Size()

		// data
		c := dataBucket(tx).Cursor()

		now := uint64(db.timeNow().Unix())

		for k, v := c.Seek(nil); k != nil; k, v = c.Next() {
			dataEntriesNum++
			dataKeysSizeBytes += len(k)
			dataValuesSizeBytes += len(v)

			item, err := unmarshalDataItem(v)
			if err != nil {
				return errors.Wrapf(err, "unmarshal data item")
			}

			if item.isExpired(now) {
				dataEntriesExpNum++
			}
		}

		// TTL
		c = ttlBucket(tx).Cursor()

		for k, v := c.Seek(nil); k != nil; k, v = c.Next() {
			ttlEntriesNum++
			ttlKeysSizeBytes += len(k)
			ttlValuesSizeBytes += len(v)
		}

		return nil
	})
	if err != nil {
		return "", errors.Wrapf(err, "scan")
	}

	totalDataSizeBytes := dataKeysSizeBytes + dataValuesSizeBytes
	totalTTLSizeBytes := ttlKeysSizeBytes + ttlValuesSizeBytes
	totalSize := totalDataSizeBytes + totalTTLSizeBytes
	avgDataEntrySize := int(float64(totalDataSizeBytes) / float64(dataEntriesNum))
	avgTTLEntrySize := int(float64(totalTTLSizeBytes) / float64(ttlEntriesNum))
	bboltStats := db.db.Stats()

	res := ""

	res += fmt.Sprintf("TOTAL DATA ENTRIES: %v\n", dataEntriesNum)
	res += fmt.Sprintf("EXPIRED ENTRIES: %v\n", dataEntriesExpNum)
	res += fmt.Sprintf("DATA KEYS SIZE: %v (%v)\n", dataKeysSizeBytes, byteCountIEC(int64(dataKeysSizeBytes)))
	res += fmt.Sprintf("DATA VALUES SIZE: %v (%v)\n", dataValuesSizeBytes, byteCountIEC(int64(dataValuesSizeBytes)))
	res += fmt.Sprintf("DATA AVG ENTRY SIZE: %v (%v)\n", avgDataEntrySize, byteCountIEC(int64(avgDataEntrySize)))
	res += fmt.Sprintf("DATA TOTAL SIZE: %v (%v)\n", totalDataSizeBytes, byteCountIEC(int64(totalDataSizeBytes)))
	res += fmt.Sprintln()
	res += fmt.Sprintf("TOTAL TTL ENTRIES: %v\n", ttlEntriesNum)
	res += fmt.Sprintf("TTL KEYS SIZE: %v (%v)\n", ttlKeysSizeBytes, byteCountIEC(int64(ttlKeysSizeBytes)))
	res += fmt.Sprintf("TTL VALUES SIZE: %v (%v)\n", ttlValuesSizeBytes, byteCountIEC(int64(ttlValuesSizeBytes)))
	res += fmt.Sprintf("TTL AVG ENTRY SIZE: %v (%v)\n", avgTTLEntrySize, byteCountIEC(int64(avgTTLEntrySize)))
	res += fmt.Sprintf("TTL TOTAL SIZE: %v (%v)\n", totalTTLSizeBytes, byteCountIEC(int64(totalTTLSizeBytes)))
	res += fmt.Sprintln()
	res += fmt.Sprintf("TOTAL SIZE: %v (%v)\n", totalSize, byteCountIEC(int64(totalSize)))
	res += fmt.Sprintln()
	res += fmt.Sprintf("BBOLT BYTES ALLOCATED IN FREE PAGES: %v (%v)\n", bboltStats.FreeAlloc, byteCountIEC(int64(bboltStats.FreeAlloc)))
	res += fmt.Sprintf("BBOLT FREE PAGE N: %v\n", bboltStats.FreePageN)
	res += fmt.Sprintf("BBOLT FREE LIST IN USE: %v (%v)\n", bboltStats.FreelistInuse, byteCountIEC(int64(bboltStats.FreelistInuse)))
	res += fmt.Sprintf("BBOLT PENDING PAGE N: %v\n", bboltStats.PendingPageN)
	res += fmt.Sprintf("BBOLT DB SIZE: %v (%v)\n", dbSizeTx, byteCountIEC(int64(dbSizeTx)))
	res += fmt.Sprintln()

	if fileSize > 0 {
		totalOverhead := float64(fileSize-int64(totalSize)) / float64(totalSize)
		res += fmt.Sprintf("TOTAL OVERHEAD: %.2f%%\n", totalOverhead*100)
	}

	return res, nil
}

func byteCountIEC(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB",
		float64(b)/float64(div), "KMGTPE"[exp])
}
