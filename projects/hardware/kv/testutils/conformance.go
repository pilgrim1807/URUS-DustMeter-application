package testutils

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"urus.city/projects/hardware/kv"
)

// TestConformance checks if a given `kv.Database` backend implements
// expected semantics (such as transaction serializability, TTL, etc).
func TestConformance(t *testing.T, mkDB MakeDBFn) {
	s := &conformanceSuite{
		t:    t,
		mkDB: adaptMaker(mkDB),
	}

	s.Run()
}

type conformanceSuite struct {
	t    *testing.T
	mkDB func() (kv.Database, func())
}

func (s *conformanceSuite) Run() {
	s.t.Run("basic-crud", s.testBasicCRUD)
	s.t.Run("prefix-scan", s.testPrefixScan)
	s.t.Run("ttl", s.testTTL)
	s.t.Run("transaction-serialization", func(t *testing.T) {
		s.testTransactionSerialization(t, 10, 1000)
	})
	s.t.Run("transaction-stale-reads", func(t *testing.T) {
		s.testTransactionStaleReads(t, 10)
	})
	s.t.Run("sequence", func(t *testing.T) {
		s.testSequence(t, 3, 100)
	})
	s.t.Run("sequence-with-tx", func(t *testing.T) {
		s.testSequenceWithTX(t, 3, 100)
	})
}

func (s *conformanceSuite) testBasicCRUD(t *testing.T) {
	r := require.New(t)
	db, cleanup := s.mkDB()
	defer cleanup()

	err := db.View(func(tx kv.ReadTransaction) error {
		_, err := tx.Get(bs("n/a"))
		r.Error(err)
		r.ErrorIs(err, kv.ErrNotFound)

		return nil
	})
	r.NoError(err)

	expAt := kv.UnixTSFromTime(time.Now().Add(1 * time.Hour))

	err = db.Update(func(tx kv.RWTransaction) error {
		_, err := tx.Get(bs("a"))
		r.Error(err)
		r.ErrorIs(err, kv.ErrNotFound)

		err = tx.Set(kv.NewEntry("a", []byte("val1")).WithExpiresAt(expAt))
		r.NoError(err)

		gotVal, err := tx.Get(bs("a"))
		r.NoError(err)
		r.Equal(kv.NewEntry("a", []byte("val1")).WithExpiresAt(expAt), gotVal)

		return nil
	})
	r.NoError(err)

	err = db.View(func(tx kv.ReadTransaction) error {
		gotVal, err := tx.Get(bs("a"))
		r.NoError(err)
		r.Equal(kv.NewEntry("a", []byte("val1")).WithExpiresAt(expAt), gotVal)

		return nil
	})
	r.NoError(err)

	err = db.Update(func(tx kv.RWTransaction) error {
		err := tx.Delete(bs("a"))
		r.NoError(err)

		err = tx.Delete(bs("a"))
		r.NoError(err)

		_, err = tx.Get(bs("a"))
		r.Error(err)
		r.ErrorIs(err, kv.ErrNotFound)

		return nil
	})
	r.NoError(err)
}

func (s *conformanceSuite) testPrefixScan(t *testing.T) {
	r := require.New(t)
	db, cleanup := s.mkDB()
	defer cleanup()

	err := db.Update(func(tx kv.RWTransaction) error {
		coll := &collector{}
		err := tx.ScanFromPrefix(bs("a"), coll)
		r.NoError(err)
		r.Empty(coll.collected)

		r.NoError(tx.Set(kv.NewEntry("a", "b")))
		r.NoError(tx.Set(kv.NewEntry("key_04", "val_04")))
		r.NoError(tx.Set(kv.NewEntry("key_02", "val_02")))
		r.NoError(tx.Set(kv.NewEntry("key_01", "val_01")))
		r.NoError(tx.Set(kv.NewEntry("key_03", "val_03")))

		coll = &collector{}
		err = tx.ScanFromPrefix(bs(""), coll)
		r.NoError(err)
		r.Equal(
			[]keyVal{
				{"a", "b"},
				{"key_01", "val_01"},
				{"key_02", "val_02"},
				{"key_03", "val_03"},
				{"key_04", "val_04"},
			},
			coll.collected,
		)

		coll = &collector{}
		err = tx.ScanFromPrefix(bs("key_"), coll)
		r.NoError(err)
		r.Equal(
			[]keyVal{
				{"key_01", "val_01"},
				{"key_02", "val_02"},
				{"key_03", "val_03"},
				{"key_04", "val_04"},
			},
			coll.collected,
		)

		coll = &collector{}
		err = tx.ScanFromPrefix(bs("key_02"), coll)
		r.NoError(err)
		r.Equal(
			[]keyVal{
				{"key_02", "val_02"},
				{"key_03", "val_03"},
				{"key_04", "val_04"},
			},
			coll.collected,
		)

		coll = &collector{stopOn: bs("key_03")}
		err = tx.ScanFromPrefix(bs("key_02"), coll)
		r.NoError(err)
		r.Equal(
			[]keyVal{
				{"key_02", "val_02"},
				{"key_03", "val_03"},
			},
			coll.collected,
		)

		return nil
	})
	r.NoError(err)
}

func (s *conformanceSuite) testTransactionSerialization(t *testing.T, numGoroutines, numIncrementsEach int) {
	r := require.New(t)
	db, cleanup := s.mkDB()
	defer cleanup()

	eg, _ := errgroup.WithContext(context.Background())

	counterKey := "myCounter"

	for ig := 0; ig < numGoroutines; ig++ {
		eg.Go(func() error {
			for ii := 0; ii < numIncrementsEach; ii++ {
				err := db.Update(func(tx kv.RWTransaction) error {
					_, err := incrementCounter(tx, counterKey)

					return err
				})
				if err != nil {
					return err
				}
			}

			return nil
		})
	}

	err := eg.Wait()
	r.NoError(err)

	err = db.View(func(tx kv.ReadTransaction) error {
		counterValue, err := getCounter(tx, counterKey)
		if err != nil {
			return err
		}

		exp := uint64(numGoroutines * numIncrementsEach)
		r.Equal(exp, counterValue, "%d != %d", exp, counterValue)

		return nil
	})
	r.NoError(err)
}

func (s *conformanceSuite) testTransactionStaleReads(t *testing.T, steps int) {
	r := require.New(t)
	db, cleanup := s.mkDB()
	defer cleanup()

	eg, _ := errgroup.WithContext(context.Background())

	key := "k1"

	start := time.Now()
	logWithElapsed := func(format string, args ...any) {
		str := fmt.Sprintf(format, args...) + fmt.Sprintf("(elapsed: %v)", time.Since(start))
		t.Logf(str)
	}

	err := db.Update(func(tx kv.RWTransaction) error {
		err := tx.Set(kv.NewEntry(key, "val0"))
		if err != nil {
			return err
		}

		return nil
	})
	r.NoError(err)

	// reader
	eg.Go(func() error {
		err := db.View(func(tx kv.ReadTransaction) error {
			val1, err := tx.Get(bs(key))
			if err != nil {
				return err
			}
			logWithElapsed("read 1: %v\n", string(val1.Value))

			time.Sleep(500 * time.Millisecond)

			val2, err := tx.Get(bs(key))
			if err != nil {
				return err
			}
			r.Equal(string(val1.Value), string(val2.Value))
			logWithElapsed("read 2: %v\n", string(val2.Value))

			time.Sleep(1000 * time.Millisecond)

			val3, err := tx.Get(bs(key))
			if err != nil {
				return err
			}
			r.Equal(string(val1.Value), string(val3.Value))
			logWithElapsed("read 3: %v\n", string(val2.Value))

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})

	time.Sleep(300 * time.Millisecond)

	// writer
	eg.Go(func() error {
		err := db.Update(func(tx kv.RWTransaction) error {
			err := tx.Set(kv.NewEntry(key, "val1"))
			if err != nil {
				return err
			}

			return err
		})
		if err != nil {
			return err
		}
		logWithElapsed("write 1 commit\n")

		time.Sleep(1000 * time.Millisecond)
		err = db.Update(func(tx kv.RWTransaction) error {
			err := tx.Set(kv.NewEntry(key, "val2"))
			if err != nil {
				return err
			}

			return err
		})
		if err != nil {
			return err
		}
		logWithElapsed("write 2 commit\n")

		return nil
	})

	err = eg.Wait()
	r.NoError(err)
}

func (s *conformanceSuite) testTTL(t *testing.T) {
	r := require.New(t)
	db, cleanup := s.mkDB()
	defer cleanup()

	err := db.Update(func(tx kv.RWTransaction) error {
		err := tx.Set(kv.NewEntry("k1", "val1"))
		r.NoError(err)

		err = tx.Set(
			kv.NewEntry("k2", "val2").
				WithExpiresAt(kv.UnixTSFromTime(time.Now().Add(100 * time.Millisecond))),
		)
		r.NoError(err)

		err = tx.Set(kv.NewEntry("k3", "val3"))
		r.NoError(err)

		return nil
	})
	r.NoError(err)

	time.Sleep(2 * time.Second)

	err = db.View(func(tx kv.ReadTransaction) error {
		val, err := tx.Get(bs("k1"))
		r.NoError(err)
		r.Equal("val1", string(val.Value))

		_, err = tx.Get(bs("k2"))
		r.Error(err)
		r.ErrorIs(err, kv.ErrNotFound)

		val, err = tx.Get(bs("k3"))
		r.NoError(err)
		r.Equal("val3", string(val.Value))

		coll := &collector{}
		err = tx.ScanFromPrefix(bs("k1"), coll)
		r.NoError(err)
		r.Equal(
			[]keyVal{
				{"k1", "val1"},
				{"k3", "val3"},
			},
			coll.collected,
		)

		return nil
	})
	r.NoError(err)
}

func (s *conformanceSuite) testSequence(t *testing.T, numGoroutines, numIncrementsEach int) {
	r := require.New(t)
	db, cleanup := s.mkDB()
	defer cleanup()

	eg, _ := errgroup.WithContext(context.Background())

	exp := []uint64{}
	totalIncr := numGoroutines * numIncrementsEach
	for i := 0; i < totalIncr; i++ {
		exp = append(exp, uint64(i+1))
	}

	seq, err := db.GetSequence(bs("myCounter"), 123)
	r.NoError(err)
	defer r.NoError(seq.Release())

	res := make([]uint64, totalIncr)

	for ig := 0; ig < numGoroutines; ig++ {
		ig := ig
		eg.Go(func() error {
			for ii := 0; ii < numIncrementsEach; ii++ {
				next, err := seq.Next(nil)
				r.NoError(err)
				res[(ig*numIncrementsEach)+ii] = next
			}

			return nil
		})
	}

	err = eg.Wait()
	r.NoError(err)

	r.ElementsMatch(exp, res)
}

func (s *conformanceSuite) testSequenceWithTX(t *testing.T, numGoroutines, numIncrementsEach int) {
	r := require.New(t)
	db, cleanup := s.mkDB()
	defer cleanup()

	eg, _ := errgroup.WithContext(context.Background())

	exp := []uint64{}
	totalIncr := numGoroutines * numIncrementsEach
	for i := 0; i < totalIncr; i++ {
		exp = append(exp, uint64(i+1))
	}

	seq, err := db.GetSequence(bs("myCounter"), 123)
	r.NoError(err)
	defer r.NoError(seq.Release())

	res := make([]uint64, totalIncr)

	for ig := 0; ig < numGoroutines; ig++ {
		ig := ig
		eg.Go(func() error {
			err := db.Update(func(tx kv.RWTransaction) error {
				for ii := 0; ii < numIncrementsEach; ii++ {
					next, err := seq.Next(tx)
					r.NoError(err)
					res[(ig*numIncrementsEach)+ii] = next
				}
				return nil
			})

			r.NoError(err)
			return nil
		})
	}

	err = eg.Wait()
	r.NoError(err)

	r.ElementsMatch(exp, res)
}
