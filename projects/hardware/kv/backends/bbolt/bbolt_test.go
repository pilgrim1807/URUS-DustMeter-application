package bbolt

import (
	"os"
	"path"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	bboltdb "go.etcd.io/bbolt"

	"urus.city/projects/hardware/kv"
	"urus.city/projects/hardware/kv/testutils"
)

func TestConformance(t *testing.T) {
	testutils.TestConformance(t, mkmkDB(fastTestOptions()))
}

func BenchmarkAll(b *testing.B) {
	testutils.Benchmark(b, mkmkDB(
		&bboltdb.Options{
			Timeout: 2 * time.Second,
		},
	))
}

func fastTestOptions() *bboltdb.Options {
	return &bboltdb.Options{
		NoSync:  true,
		Timeout: 2 * time.Second,
	}
}

func TestEdgeCases(t *testing.T) {
	r := require.New(t)

	timeNow, setTime := mkTimeMachine()

	db, cleanup := mustMkLocalTestDB(t, timeNow)
	defer cleanup()

	// TIME WARP
	setTime(1)

	err := db.Update(func(tx kv.RWTransaction) error {
		err := tx.Set(kv.NewEntry("", ""))
		r.Error(err)
		r.EqualError(err, "key is required")

		err = tx.Set(
			kv.NewEntry[string, kv.Value]("k", nil).
				WithExpiresAt(kv.UnixTSFromTime(timeNow().Add(30 * time.Second))),
		)
		r.NoError(err)

		val, err := tx.Get(bs("k"))
		r.NoError(err)
		r.Equal(kv.NewEntry("k", "").WithExpiresAt(31), val)

		_, err = tx.Get(nil)
		r.Error(err)
		r.Equal(kv.ErrNotFound, err)

		err = tx.ScanFromPrefix(nil, kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
			r.Equal("k", string(e.Key))
			return true, nil
		}))
		r.NoError(err)

		return nil
	})
	r.NoError(err)

	dataKeys := getKeys(t, db.db, dataBucketName, stringify)
	r.Equal(
		[]string{
			"k",
		},
		dataKeys,
	)

	ttlKeys := getKeys(t, db.db, ttlBucketName, unmarshalTTLKey)
	r.Equal(
		[]prettyTTLKey{
			{31, "k"},
		},
		prettifyTLKeys(ttlKeys),
	)
}

func TestTTLCrud(t *testing.T) {
	r := require.New(t)

	timeNow, setTime := mkTimeMachine()

	db, cleanup := mustMkLocalTestDB(t, timeNow)
	defer cleanup()

	// TIME WARP
	setTime(1)

	err := db.Update(func(tx kv.RWTransaction) error {
		err := tx.Set(kv.NewEntry("k1-nottl", "v"))
		r.NoError(err)

		err = tx.Set(
			kv.NewEntry("k2-ttl-30sec", "v").
				WithExpiresAt(
					kv.UnixTSFromTime(timeNow().Add(30 * time.Second)),
				),
		)
		r.NoError(err)

		err = tx.Set(
			kv.NewEntry("k3-ttl-10sec", "v").
				WithExpiresAt(
					kv.UnixTSFromTime(timeNow().Add(10 * time.Second)),
				),
		)
		r.NoError(err)

		return nil
	})
	r.NoError(err)

	dataKeys := getKeys(t, db.db, dataBucketName, stringify)
	r.Equal(
		[]string{
			"k1-nottl",
			"k2-ttl-30sec",
			"k3-ttl-10sec",
		},
		dataKeys,
	)

	ttlKeys := getKeys(t, db.db, ttlBucketName, unmarshalTTLKey)
	r.Equal(
		[]prettyTTLKey{
			{11, "k3-ttl-10sec"},
			{31, "k2-ttl-30sec"},
		},
		prettifyTLKeys(ttlKeys),
	)

	// TIME WARP
	setTime(2)

	// test updating TTL
	err = db.Update(func(tx kv.RWTransaction) error {
		// updates a record which didn't have a TTL before
		err := tx.Set(
			kv.NewEntry("k1-nottl", "v").
				WithExpiresAt(
					kv.UnixTSFromTime(timeNow().Add(15 * time.Second)),
				),
		)
		r.NoError(err)

		// updates a record which had a TTL before
		err = tx.Set(
			kv.NewEntry("k3-ttl-10sec", "v").
				WithExpiresAt(
					kv.UnixTSFromTime(timeNow().Add(10 * time.Second)),
				),
		)
		r.NoError(err)

		// updates a record which had a TTL before (clears TTL)
		err = tx.Set(kv.NewEntry("k2-ttl-30sec", "v"))
		r.NoError(err)

		return nil
	})
	r.NoError(err)

	dataKeys = getKeys(t, db.db, dataBucketName, stringify)
	r.Equal(
		[]string{
			"k1-nottl",
			"k2-ttl-30sec",
			"k3-ttl-10sec",
		},
		dataKeys,
	)

	ttlKeys = getKeys(t, db.db, ttlBucketName, unmarshalTTLKey)
	r.Equal(
		[]prettyTTLKey{
			{12, "k3-ttl-10sec"}, // this one's been updated
			{17, "k1-nottl"},     // this one's been added
		},
		prettifyTLKeys(ttlKeys),
	)

	// test deleting TTL
	err = db.Update(func(tx kv.RWTransaction) error {
		err = tx.Delete(bs("k1-nottl"))
		r.NoError(err)

		return nil
	})
	r.NoError(err)

	ttlKeys = getKeys(t, db.db, ttlBucketName, unmarshalTTLKey)
	r.Equal(
		[]prettyTTLKey{
			{12, "k3-ttl-10sec"},
		},
		prettifyTLKeys(ttlKeys),
	)
}

func TestTTLCleanup(t *testing.T) {
	r := require.New(t)

	timeNow, setTime := mkTimeMachine()

	db, cleanup := mustMkLocalTestDB(t, timeNow)
	defer cleanup()

	numCleanedUp, err := db.CleanupExpiredRecords()
	r.NoError(err)
	r.Equal(0, numCleanedUp)

	// TIME WARP
	setTime(1)

	err = db.Update(func(tx kv.RWTransaction) error {
		err := tx.Set(kv.NewEntry("k1-nottl", "v"))
		r.NoError(err)

		err = tx.Set(
			kv.NewEntry("k2-ttl-30sec", "v").
				WithExpiresAt(
					kv.UnixTSFromTime(timeNow().Add(30 * time.Second)),
				),
		)
		r.NoError(err)

		err = tx.Set(
			kv.NewEntry("k3-ttl-10sec", "v").
				WithExpiresAt(
					kv.UnixTSFromTime(timeNow().Add(10 * time.Second)),
				),
		)
		r.NoError(err)

		return nil
	})
	r.NoError(err)

	dataKeys := getKeys(t, db.db, dataBucketName, stringify)
	r.Equal(
		[]string{
			"k1-nottl",
			"k2-ttl-30sec",
			"k3-ttl-10sec",
		},
		dataKeys,
	)

	ttlKeys := getKeys(t, db.db, ttlBucketName, unmarshalTTLKey)
	r.Equal(
		[]prettyTTLKey{
			{11, "k3-ttl-10sec"},
			{31, "k2-ttl-30sec"},
		},
		prettifyTLKeys(ttlKeys),
	)

	// TIME WARP
	setTime(15)

	numCleanedUp, err = db.CleanupExpiredRecords()
	r.NoError(err)
	r.Equal(1, numCleanedUp)

	dataKeys = getKeys(t, db.db, dataBucketName, stringify)
	r.Equal(
		[]string{
			"k1-nottl",
			"k2-ttl-30sec",
		},
		dataKeys,
	)

	ttlKeys = getKeys(t, db.db, ttlBucketName, unmarshalTTLKey)
	r.Equal(
		[]prettyTTLKey{
			{31, "k2-ttl-30sec"},
		},
		prettifyTLKeys(ttlKeys),
	)

	// TIME WARP
	setTime(150)

	numCleanedUp, err = db.CleanupExpiredRecords()
	r.NoError(err)
	r.Equal(1, numCleanedUp)

	dataKeys = getKeys(t, db.db, dataBucketName, stringify)
	r.Equal(
		[]string{
			"k1-nottl",
		},
		dataKeys,
	)

	ttlKeys = getKeys(t, db.db, ttlBucketName, unmarshalTTLKey)
	r.Equal(
		[]prettyTTLKey{},
		prettifyTLKeys(ttlKeys),
	)
}

func getKeys[T any](
	t *testing.T,
	bdb *bboltdb.DB,
	bucketName string,
	unmarshalFn func([]byte) (T, error),
) []T {
	r := require.New(t)
	res := []T{}

	err := bdb.View(func(tx *bboltdb.Tx) error {
		bucket := tx.Bucket(bs(bucketName))
		r.NotNil(bucket)

		c := bucket.Cursor()
		for k, _ := c.First(); k != nil; k, _ = c.Next() {
			x, err := unmarshalFn(k)
			r.NoError(err)

			res = append(res, x)
		}

		return nil
	})
	r.NoError(err)

	return res
}

func stringify(bs []byte) (string, error) {
	return string(bs), nil
}

type prettyTTLKey struct {
	expiresAt int64
	dataKey   string
}

func prettifyTLKeys(tks []ttlKey) []prettyTTLKey {
	return lo.Map(tks, func(tk ttlKey, _ int) prettyTTLKey {
		return prettyTTLKey{
			expiresAt: int64(tk.expiresAt),
			dataKey:   string(tk.dataKey),
		}
	})
}

func mkmkDB(options *bboltdb.Options) testutils.MakeDBFn {
	return func() (kv.Database, testutils.CleanupFn, error) {
		return mkDB(options, time.Now)
	}
}

func mustMkLocalTestDB(t *testing.T, timeNow func() time.Time) (*Database, testutils.CleanupFn) {
	db, cleanup, err := mkDB(fastTestOptions(), timeNow)
	require.NoError(t, err)
	return db, cleanup
}

func mkDB(options *bboltdb.Options, timeNow func() time.Time) (*Database, testutils.CleanupFn, error) {
	dir, err := os.MkdirTemp("", "bbolttest")
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() error {
		return os.RemoveAll(dir)
	}

	bdb, err := bboltdb.Open(
		path.Join(dir, "data.db"),
		0o600,
		options,
	)
	if err != nil {
		return nil, cleanup, err
	}

	db, err := NewWithTimeNow(bdb, timeNow)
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

func bs(s string) []byte {
	return []byte(s)
}

func mkTimeMachine() (func() time.Time, func(int)) {
	lock := sync.Mutex{}
	curTime := time.Unix(0, 0)

	timeNow := func() time.Time {
		lock.Lock()
		defer lock.Unlock()

		return curTime
	}

	setTime := func(timeSeconds int) {
		lock.Lock()
		defer lock.Unlock()

		curTime = time.Unix(int64(timeSeconds), 0)
	}

	return timeNow, setTime
}
