package tmpdb

import (
	"os"
	"path"
	"time"

	bboltdb "go.etcd.io/bbolt"

	"urus.city/projects/hardware/kv"
	"urus.city/projects/hardware/kv/backends/bbolt"
)

// New creates a `kv.Database` instance for use in tests.
// Along with the instance it returns a cleanup function, which needs to be run
// to free up resources. It's a good idea to `defer` its run right after
// the call to `New`.
func New() (kv.Database, func() error, error) {
	dir, err := os.MkdirTemp("", "tmpkvdb")
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() error {
		return os.RemoveAll(dir)
	}

	bdb, err := bboltdb.Open(
		path.Join(dir, "data.db"),
		0o600,
		&bboltdb.Options{
			NoSync:  true,
			Timeout: 2 * time.Second,
		},
	)
	if err != nil {
		return nil, cleanup, err
	}

	db, err := bbolt.New(bdb)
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
