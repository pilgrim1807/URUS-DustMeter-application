package badger


import (
	"os"
	"testing"

	badgerdb "github.com/dgraph-io/badger/v4"

	"urus.city/projects/hardware/kv"
	"urus.city/projects/hardware/kv/testutils"
)

func mkDB() (kv.Database, testutils.CleanupFn, error) {
	dir, err := os.MkdirTemp("", "badgertest")
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() error {
		return os.RemoveAll(dir)
	}

	opts := badgerdb.DefaultOptions(dir)
	opts.Logger = nil

	bdb, err := badgerdb.Open(opts)
	if err != nil {
		return nil, cleanup, err
	}

	db, err := New(bdb)
	if err != nil {
		return nil, cleanup, err
	}

	cleanupAll := func() error {
		err := bdb.Close()
		if err != nil {
			os.RemoveAll(dir)
			return err
		}
		return os.RemoveAll(dir)
	}

	return db, cleanupAll, nil
}

func TestConformance(t *testing.T) {
	testutils.TestConformance(t, mkDB)
}

func BenchmarkAll(b *testing.B) {
	testutils.Benchmark(b, mkDB)
}
