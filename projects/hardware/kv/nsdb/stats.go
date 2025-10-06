package nsdb

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/kv"
	nsproto "urus.city/projects/hardware/kv/nsdb/proto"
)

type nsInfo struct {
	path           path
	meta           *nsproto.NamespaceMeta
	keySizeBytes   int
	valueSizeBytes int
}

type recordStats struct {
	count           int
	keysSizeBytes   int
	valuesSizeBytes int
}

// StatsString returns some randomly formatted string containing stats about
// the DB. It includes key/value sizes and more.
//
// NB: it's a very slow operation. Use for debug purposes only!
func (db *Database) StatsString() (string, error) {
	res := ""

	nss, err := db.listNamespaces()
	if err != nil {
		return "", errors.Wrapf(err, "list namespaces")
	}

	rss, err := db.getRecordStats()
	if err != nil {
		return "", errors.Wrapf(err, "get record stats")
	}

	dataKeysSize := 0
	dataValuesSize := 0
	dataEntriesNum := 0
	for _, rs := range rss {
		dataKeysSize += rs.keysSizeBytes
		dataValuesSize += rs.valuesSizeBytes
		dataEntriesNum += rs.count
	}

	metadataKeysSize := 0
	metadataValuesSize := 0
	metadataEntriesNum := len(nss)

	// var prevPath path
	for _, ns := range nss {
		metadataKeysSize += ns.keySizeBytes
		metadataValuesSize += ns.valueSizeBytes

		indent := strings.Repeat("-", lo.Max([]int{0, len(ns.path) - 1}))

		rsStr := "no entries"
		if rs, ok := rss[ns.meta.Id]; ok {
			rsStr = fmt.Sprintf(
				"entries: %v; size: %v B (keys: %v B; values: %v B)",
				rs.count,
				rs.keysSizeBytes+rs.valuesSizeBytes,
				rs.keysSizeBytes,
				rs.valuesSizeBytes,
			)
			delete(rss, ns.meta.Id)
		}

		res += fmt.Sprintf("%v[%v] %v (%v)\n", indent, ns.meta.Id, pathString(ns.path), rsStr)
	}

	res += fmt.Sprintln()

	if len(rss) > 0 {
		res += fmt.Sprintf("WARNING! orphaned records: %+v\n", rss)
		res += fmt.Sprintln()
	}

	totalMetadataSizeBytes := metadataKeysSize + metadataValuesSize
	totalDataSizeBytes := dataKeysSize + dataValuesSize
	totalSizeBytes := totalMetadataSizeBytes + totalDataSizeBytes

	avgMetadataEntrySize := int(float64(totalMetadataSizeBytes) / float64(metadataEntriesNum))
	avgDataEntrySize := int(float64(totalDataSizeBytes) / float64(dataEntriesNum))

	res += fmt.Sprintf("TOTAL METADATA ENTRIES: %v\n", metadataEntriesNum)
	res += fmt.Sprintf("TOTAL METADATA SIZE: %v (%v)\n", totalMetadataSizeBytes, byteCountIEC(int64(totalMetadataSizeBytes)))
	res += fmt.Sprintf("AVG METADATA ENTRY SIZE: %v (%v)\n", avgMetadataEntrySize, byteCountIEC(int64(avgMetadataEntrySize)))
	res += fmt.Sprintln()
	res += fmt.Sprintf("TOTAL DATA ENTRIES: %v\n", dataEntriesNum)
	res += fmt.Sprintf("TOTAL DATA SIZE: %v (%v)\n", totalDataSizeBytes, byteCountIEC(int64(totalDataSizeBytes)))
	res += fmt.Sprintf("AVG DATA ENTRY SIZE: %v (%v)\n", avgDataEntrySize, byteCountIEC(int64(avgDataEntrySize)))
	res += fmt.Sprintln()
	res += fmt.Sprintf("TOTAL SIZE: %v (%v)\n", totalSizeBytes, byteCountIEC(int64(totalSizeBytes)))

	return res, nil
}

func (db *Database) listNamespaces() ([]nsInfo, error) {
	prefix := prefixIndexKey(nil)

	res := []nsInfo{}

	err := db.kvdb.View(func(tx kv.ReadTransaction) error {
		err := tx.ScanFromPrefix(
			prefix,
			kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
				if !bytes.HasPrefix(e.Key, prefix) {
					return false, nil
				}

				pathBytes := e.Key[1:]
				p, err := unmarshalPath(pathBytes)
				if err != nil {
					return false, errors.Wrapf(err, "unmarshal path")
				}

				meta, err := unmarshalMeta(e.Value)
				if err != nil {
					return false, errors.Wrapf(err, "unmarshal meta")
				}

				res = append(res, nsInfo{
					path:           p,
					meta:           meta,
					keySizeBytes:   len(e.Key),
					valueSizeBytes: len(e.Value),
				})

				return true, nil
			}),
		)
		if err != nil {
			return errors.Wrapf(err, "scan inner")
		}

		return nil
	})
	if err != nil {
		return nil, errors.Wrapf(err, "inner view")
	}

	return res, nil
}

func (db *Database) getRecordStats() (map[uint64]*recordStats, error) {
	prefix := singleB(recordKindData)

	res := map[uint64]*recordStats{}

	err := db.kvdb.View(func(tx kv.ReadTransaction) error {
		err := tx.ScanFromPrefix(
			prefix,
			kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
				if !bytes.HasPrefix(e.Key, prefix) {
					return false, nil
				}

				dataKey := e.Key[1:]

				// 8bytes for ID
				if len(dataKey) < 8 {
					return false, fmt.Errorf("key is expected to be at least 8 B, was %v", len(dataKey))
				}

				nsIDBytes := dataKey[:8]

				nsID, err := unmarshalID(nsIDBytes)
				if err != nil {
					return false, errors.Wrapf(err, "unmarshal ns ID")
				}

				if rs, ok := res[nsID]; ok {
					rs.count++
					rs.keysSizeBytes += len(e.Key)
					rs.valuesSizeBytes += len(e.Value)

				} else {
					res[nsID] = &recordStats{
						count:           1,
						keysSizeBytes:   len(e.Key),
						valuesSizeBytes: len(e.Value),
					}
				}

				return true, nil
			}),
		)
		if err != nil {
			return errors.Wrapf(err, "scan inner")
		}

		return nil
	})
	if err != nil {
		return nil, errors.Wrapf(err, "inner view")
	}

	return res, nil
}

func pathString(p path) string {
	return strings.Join(
		lo.Map(p, func(el kv.Key, _ int) string {
			return strings.ReplaceAll(string(el), ":", "\\:")
		}),
		":",
	)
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
