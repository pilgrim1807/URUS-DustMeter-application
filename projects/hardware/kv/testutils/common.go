package testutils

import (
	"fmt"

	"urus.city/projects/hardware/kv"
)

type (
	// MakeDBFn is a function which constructs a DB instanse for testing.
	MakeDBFn = func() (kv.Database, CleanupFn, error)
	// CleanupFn is a function which performs a clean-up after a DB test.
	CleanupFn = func() error
)

func bs(skey string) []byte {
	return []byte(skey)
}

func adaptMaker(mkDB MakeDBFn) func() (kv.Database, func()) {
	return func() (kv.Database, func()) {
		db, cleanup, err := mkDB()
		if err != nil {
			if cleanup != nil {
				cleanup()
			}
			panic(fmt.Sprintf("FAILED TO INIT DB: %v", err))
		}

		return db, func() {
			err := cleanup()
			if err != nil {
				panic(fmt.Sprintf("FAILED TO CLEANUP DB: %v", err))
			}
		}
	}
}

type keyValB struct {
	k []byte
	v []byte
}
