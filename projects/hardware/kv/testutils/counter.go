package testutils

import (
	"errors"
	"strconv"

	"urus.city/projects/hardware/kv"
)

func getCounter(tx kv.ReadTransaction, key string) (uint64, error) {
	v, err := tx.Get(bs(key))
	if err != nil {
		return 0, err
	}
	x, err := strconv.ParseUint(string(v.Value), 10, 64)
	return x, err
}

func incrementCounter(tx kv.RWTransaction, key string) (uint64, error) {
	v, err := tx.Get(bs(key))
	if err != nil {
		if errors.Is(err, kv.ErrNotFound) {
			err := tx.Set(kv.NewEntry(key, "1"))
			return 1, err
		}
		return 0, err
	}
	x, err := strconv.ParseUint(string(v.Value), 10, 64)
	if err != nil {
		return 0, err
	}
	x++

	err = tx.Set(kv.NewEntry(key, strconv.FormatUint(x, 10)))
	return x, err
}
