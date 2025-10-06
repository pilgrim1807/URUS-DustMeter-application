package sqlite

import (
	"database/sql"
	"fmt"
	"os"
	"path"
	"sync"
	"testing"
	"time"

	sq "github.com/Masterminds/squirrel"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/kv"
	"urus.city/projects/hardware/kv/testutils"
)

func TestConformance(t *testing.T) {
	testutils.TestConformance(t, mkmkDB())
}

func BenchmarkAll(b *testing.B) {
	testutils.Benchmark(b, mkmkDB())
}

func TestKeyOrder(t *testing.T) {
	r := require.New(t)

	timeNow, _ := mkTimeMachine()

	db, cleanup := mustMkLocalTestDB(t, timeNow)
	defer cleanup()

	err := db.Update(func(tx kv.RWTransaction) error {
		for i := 100; i > 0; i-- {
			err := tx.Set(kv.NewEntry(
				fmt.Sprintf("k%03d", i),
				"vX",
			))
			r.NoError(err)
		}

		allKs := []string{}

		tx.ScanFromPrefix(nil, kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
			allKs = append(allKs, string(e.Key))
			return true, nil
		}))

		r.Equal([]string{"k001", "k002"}, allKs[:2])

		return nil
	})
	r.NoError(err)
}

func TestUpsert(t *testing.T) {
	r := require.New(t)

	timeNow, _ := mkTimeMachine()

	db, cleanup := mustMkLocalTestDB(t, timeNow)
	defer cleanup()

	err := db.Update(func(tx kv.RWTransaction) error {
		err := tx.Set(kv.NewEntry("k1", "v1"))
		r.NoError(err)

		upserted := kv.NewEntry("k1", "v2").
			WithExpiresAt(kv.UnixTSFromTime(timeNow().Add(1 * time.Minute)))

		err = tx.Set(upserted)
		r.NoError(err)

		e, err := tx.Get(bs("k1"))
		r.NoError(err)

		r.Equal(upserted, e, string(e.Key))

		return nil
	})
	r.NoError(err)
}

func TestRollback(t *testing.T) {
	r := require.New(t)

	timeNow, _ := mkTimeMachine()

	db, cleanup := mustMkLocalTestDB(t, timeNow)
	defer cleanup()

	err := db.Update(func(tx kv.RWTransaction) error {
		err := tx.Set(kv.NewEntry("k1", "v1"))
		r.NoError(err)

		return nil
	})
	r.NoError(err)

	err = db.Update(func(tx kv.RWTransaction) error {
		err := tx.Set(kv.NewEntry("k1", "v2"))
		r.NoError(err)

		return fmt.Errorf("hello")
	})
	r.Error(err)

	err = db.View(func(tx kv.ReadTransaction) error {
		e, err := tx.Get(bs("k1"))
		r.NoError(err)

		r.Equal(bs("v1"), e.Value)

		return nil
	})
	r.NoError(err)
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
		r.Equal(kv.NewEntry("k", []byte(nil)).WithExpiresAt(31), val)

		_, err = tx.Get(nil)
		r.Error(err)
		r.ErrorIs(err, kv.ErrNotFound)

		err = tx.ScanFromPrefix(nil, kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
			r.Equal("k", string(e.Key))
			return true, nil
		}))
		r.NoError(err)

		err = tx.ScanFromPrefix(bs("zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz"), kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
			r.True(false) // should never be called
			return true, nil
		}))
		r.NoError(err)

		return nil
	})
	r.NoError(err)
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

	dataKeys := getKeys(t, db.db, kvTableName, stringify)
	r.Equal(
		[]string{
			"k1-nottl",
			"k2-ttl-30sec",
			"k3-ttl-10sec",
		},
		dataKeys,
	)

	// TIME WARP
	setTime(15)

	numCleanedUp, err = db.CleanupExpiredRecords()
	r.NoError(err)
	r.Equal(1, numCleanedUp)

	dataKeys = getKeys(t, db.db, kvTableName, stringify)
	r.Equal(
		[]string{
			"k1-nottl",
			"k2-ttl-30sec",
		},
		dataKeys,
	)

	// TIME WARP
	setTime(150)

	numCleanedUp, err = db.CleanupExpiredRecords()
	r.NoError(err)
	r.Equal(1, numCleanedUp)

	dataKeys = getKeys(t, db.db, kvTableName, stringify)
	r.Equal(
		[]string{
			"k1-nottl",
		},
		dataKeys,
	)
}

func getKeys[T any](
	t *testing.T,
	sqldb *sql.DB,
	tableName string,
	unmarshalFn func([]byte) (T, error),
) []T {
	r := require.New(t)

	rows, err := sq.
		Select("k", "v", "expires_at").
		From(tableName).
		OrderBy("k").
		RunWith(sqldb).
		Query()

	r.NoError(err)
	defer rows.Close()

	res := []T{}

	for rows.Next() {
		e := &kv.Entry{}
		var expiresAt sql.NullInt64

		err = rows.Scan(&e.Key, &e.Value, &expiresAt)
		r.NoError(err)

		if expiresAt.Valid {
			e.ExpiresAt = uint64(expiresAt.Int64)
		}

		umk, err := unmarshalFn(e.Key)
		r.NoError(err)

		res = append(res, umk)
	}
	r.NoError(rows.Err())

	return res
}

func stringify(bs []byte) (string, error) {
	return string(bs), nil
}

func mkmkDB() testutils.MakeDBFn {
	return func() (kv.Database, testutils.CleanupFn, error) {
		return mkDB(time.Now)
	}
}

func mustMkLocalTestDB(t *testing.T, timeNow func() time.Time) (*Database, testutils.CleanupFn) {
	db, cleanup, err := mkDB(timeNow)
	require.NoError(t, err)
	return db, cleanup
}

func mkDB(timeNow func() time.Time) (*Database, testutils.CleanupFn, error) {
	dir, err := os.MkdirTemp("", "sqlitettest")
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() error {
		return os.RemoveAll(dir)
	}

	sqldb, err := sql.Open("sqlite3", path.Join(dir, "data.db"))
	if err != nil {
		return nil, cleanup, err
	}

	db, err := NewWithTimeNow(sqldb, timeNow)
	if err != nil {
		return nil, cleanup, err
	}

	cleanupAll := func() error {
		err := sqldb.Close()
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
