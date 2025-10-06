package nsdb

import (
	"encoding/base64"
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/kv"
	"urus.city/projects/hardware/kv/nsdb/proto"
	"urus.city/projects/hardware/kv/testutils"
	"urus.city/projects/hardware/kv/testutils/tmpdb"
)

func TestConformance(t *testing.T) {
	testutils.TestConformance(t, func() (kv.Database, testutils.CleanupFn, error) {
		kvdb, cleanup, err := tmpdb.New()
		if err != nil {
			return nil, cleanup, err
		}

		db, err := New(kvdb)
		if err != nil {
			return nil, cleanup, err
		}

		return db.Namespace(bs("A")), cleanup, err
	})
}

func TestIsolation(t *testing.T) {
	cases := []struct {
		name string

		mkNSs func(db *Database) (*Namespace, *Namespace)
	}{
		{
			name: "two first level NS's",

			mkNSs: func(db *Database) (*Namespace, *Namespace) {
				return db.Namespace(bs("A")), db.Namespace(bs("B"))
			},
		},
		{
			name: "two second level NS's",

			mkNSs: func(db *Database) (*Namespace, *Namespace) {
				ns := db.Namespace(bs("some"))
				return ns.Namespace(bs("A")), ns.Namespace(bs("B"))
			},
		},
		{
			name: "first and seconds level NS's",

			mkNSs: func(db *Database) (*Namespace, *Namespace) {
				nsA := db.Namespace(bs("A"))
				nsB := nsA.Namespace(bs("A"))
				return nsA, nsB
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			kvdb, cleanup, err := tmpdb.New()
			defer cleanup()
			r.NoError(err)

			db, err := New(kvdb)
			r.NoError(err)

			nsA, nsB := tc.mkNSs(db)
			testIsolation(t, nsA, nsB)
		})
	}
}

func testIsolation(t *testing.T, nsA, nsB *Namespace) {
	r := require.New(t)

	// insert some values in both DBs
	err := nsA.Update(func(tx kv.RWTransaction) error {
		err := tx.Set(kv.NewEntry("k1", "v-a1"))
		r.NoError(err)
		err = tx.Set(kv.NewEntry("k2", "v-a2"))
		r.NoError(err)

		val, err := tx.Get(bs("k1"))
		r.NoError(err)
		r.Equal(kv.NewEntry("k1", "v-a1"), val)

		return nil
	})
	r.NoError(err)

	err = nsB.Update(func(tx kv.RWTransaction) error {
		err := tx.Set(kv.NewEntry("k1", "v-b1"))
		r.NoError(err)
		err = tx.Set(kv.NewEntry("k2", "v-b2"))
		r.NoError(err)

		val, err := tx.Get(bs("k1"))
		r.NoError(err)
		r.Equal(kv.NewEntry("k1", "v-b1"), val)

		return nil
	})
	r.NoError(err)

	// check we don't Get values from one DB in the other
	err = nsA.View(func(tx kv.ReadTransaction) error {
		val, err := tx.Get(bs("k2"))
		r.NoError(err)
		r.Equal(kv.NewEntry("k2", "v-a2"), val)

		return nil
	})
	r.NoError(err)

	// check we Delete values from the right db
	err = nsA.Update(func(tx kv.RWTransaction) error {
		val, err := tx.Get(bs("k1"))
		r.NoError(err)
		r.Equal(kv.NewEntry("k1", "v-a1"), val)

		err = tx.Delete(bs("k1"))
		r.NoError(err)

		_, err = tx.Get(bs("k1"))
		r.Error(err)
		r.ErrorIs(err, kv.ErrNotFound)

		return nil
	})
	r.NoError(err)

	// check we see only values from the right db in scans
	err = nsA.View(func(tx kv.ReadTransaction) error {
		res := []strEntry{}
		err := tx.ScanFromPrefix(nil, kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
			res = append(res, strEntry{string(e.Key), string(e.Value), e.ExpiresAt})
			return true, nil
		}))
		r.NoError(err)
		r.Equal(
			[]strEntry{
				{"k2", "v-a2", 0},
			},
			res,
		)

		return nil
	})
	r.NoError(err)
}

func TestMultiTransactions(t *testing.T) {
	r := require.New(t)

	kvdb, cleanup, err := tmpdb.New()
	defer cleanup()
	r.NoError(err)

	db, err := New(kvdb)
	r.NoError(err)

	root := db.Namespace(bs("root"))

	// everything is empty now
	err = root.MultiView(func(tx *ReadTransaction) error {
		_, err := tx.Get(bs("k1"))
		r.Error(err)
		r.ErrorIs(err, kv.ErrNotFound)

		_, err = tx.
			Namespace(bs("sub1")).
			Get(bs("k1"))
		r.Error(err)
		r.ErrorIs(err, kv.ErrNotFound)

		_, err = tx.
			Namespace(bs("sub1")).
			Namespace(bs("sub11")).
			Get(bs("k1"))
		r.Error(err)
		r.ErrorIs(err, kv.ErrNotFound)

		return nil
	})
	r.NoError(err)

	// insert data
	err = root.MultiUpdate(func(tx *RWTransaction) error {
		// set some keys:
		// root:                  [k1: root-v1]
		// root -> sub1:          [k1: sub1-v1]
		// root -> sub1 -> sub11: [k1: sub11-v1, k2: sub11-v2]

		err := tx.Set(kv.NewEntry("k1", "root-v1"))
		r.NoError(err)

		err = tx.
			Namespace(bs("sub1")).
			Set(kv.NewEntry("k1", "sub1-v1"))
		r.NoError(err)

		err = tx.
			Namespace(bs("sub1")).
			Namespace(bs("sub11")).
			Set(kv.NewEntry("k1", "sub11-v1"))
		r.NoError(err)

		err = tx.
			Namespace(bs("sub1")).
			Namespace(bs("sub11")).
			Set(kv.NewEntry("k2", "sub11-v2"))
		r.NoError(err)

		return nil
	})
	r.NoError(err)

	// check we see it in multiview
	err = root.MultiView(func(tx *ReadTransaction) error {
		e, err := tx.Get(bs("k1"))
		r.NoError(err)
		r.Equal(kv.NewEntry("k1", "root-v1"), e)

		e, err = tx.
			Namespace(bs("sub1")).
			Get(bs("k1"))
		r.NoError(err)
		r.Equal(kv.NewEntry("k1", "sub1-v1"), e)

		e, err = tx.
			Namespace(bs("sub1")).
			Namespace(bs("sub11")).
			Get(bs("k1"))
		r.NoError(err)
		r.Equal(kv.NewEntry("k1", "sub11-v1"), e)

		e, err = tx.
			Namespace(bs("sub1")).
			Namespace(bs("sub11")).
			Get(bs("k2"))
		r.NoError(err)
		r.Equal(kv.NewEntry("k2", "sub11-v2"), e)

		// scan whole subnamespace
		res := []*kv.Entry{}
		err = tx.
			Namespace(bs("sub1")).
			Namespace(bs("sub11")).
			ScanFromPrefix(nil, kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
				res = append(res, e)
				return true, nil
			}))
		r.NoError(err)
		r.Equal(
			[]*kv.Entry{
				kv.NewEntry("k1", "sub11-v1"),
				kv.NewEntry("k2", "sub11-v2"),
			},
			res,
		)

		return nil
	})
	r.NoError(err)

	// check we see it from a normal transaction
	err = root.
		Namespace(bs("sub1")).
		Namespace(bs("sub11")).
		View(func(tx kv.ReadTransaction) error {
			e, err := tx.Get(bs("k2"))
			r.NoError(err)
			r.Equal(kv.NewEntry("k2", "sub11-v2"), e)

			return nil
		})
	r.NoError(err)

	// lastly test the deletes
	err = root.MultiUpdate(func(tx *RWTransaction) error {
		err := tx.
			Namespace(bs("sub1")).
			Namespace(bs("sub11")).
			Delete(bs("k2"))
		r.NoError(err)

		return nil
	})
	r.NoError(err)

	err = root.
		Namespace(bs("sub1")).
		Namespace(bs("sub11")).
		View(func(tx kv.ReadTransaction) error {
			_, err := tx.Get(bs("k2"))
			r.Error(err)
			r.ErrorIs(err, kv.ErrNotFound)

			return nil
		})
	r.NoError(err)
}

func TestLayout(t *testing.T) {
	r := require.New(t)

	kvdb, cleanup, err := tmpdb.New()
	defer cleanup()
	r.NoError(err)

	db, err := New(kvdb)
	r.NoError(err)

	nsA := db.Namespace(bs("A"))
	nsAC := nsA.Namespace(bs("C"))
	nsB := db.Namespace(bs("B"))

	insertEntries(
		nsA,
		kv.NewEntry("k-a1", "v-a1"),
		kv.NewEntry("k-a2", "v-a2"),
	)
	insertEntries(
		nsAC,
		kv.NewEntry("k-ac1", "v-ac1"),
	)
	insertEntries(
		nsB,
		kv.NewEntry("k-b1", "v-b1"),
	)

	innerEntries := getEntries(kvdb)

	r.Equal(
		[]*kv.Entry{
			// data records

			// nsA
			kv.NewEntry(
				concat([][]byte{
					singleB('d'),
					marshalID(1),
					bs("k-a1"),
				}),
				"v-a1",
			),
			kv.NewEntry(
				concat([][]byte{
					singleB('d'),
					marshalID(1),
					bs("k-a2"),
				}),
				"v-a2",
			),

			// nsAC
			kv.NewEntry(
				concat([][]byte{
					singleB('d'),
					marshalID(2),
					bs("k-ac1"),
				}),
				"v-ac1",
			),

			// nsB
			kv.NewEntry(
				concat([][]byte{
					singleB('d'),
					marshalID(3),
					bs("k-b1"),
				}),
				"v-b1",
			),

			// index records

			// nsA
			kv.NewEntry(
				concat([][]byte{
					singleB('i'),
					b64("A"),
				}),
				lo.Must(marshalMeta(&proto.NamespaceMeta{Id: 1})),
			),

			// nsAC
			kv.NewEntry(
				concat([][]byte{
					singleB('i'),
					b64("A"),
					singleB(':'),
					b64("C"),
				}),
				lo.Must(marshalMeta(&proto.NamespaceMeta{Id: 2})),
			),

			// nsB
			kv.NewEntry(
				concat([][]byte{
					singleB('i'),
					b64("B"),
				}),
				lo.Must(marshalMeta(&proto.NamespaceMeta{Id: 3})),
			),
		},
		innerEntries,
	)
}

func TestCleanupEmptyNamespaces(t *testing.T) {
	r := require.New(t)

	kvdb, cleanup, err := tmpdb.New()
	defer cleanup()
	r.NoError(err)

	db, err := New(kvdb)
	r.NoError(err)

	nsA := db.Namespace(bs("A"))
	nsB := db.Namespace(bs("B"))

	insertEntries(
		nsA,
		kv.NewEntry("k-a1", "v-a1"),
	)
	insertEntries(
		nsB,
		kv.NewEntry("k-b1", "v-b1"),
	)

	initialRecords := []*kv.Entry{
		// data records

		// nsA
		kv.NewEntry(
			concat([][]byte{
				singleB('d'),
				marshalID(1),
				bs("k-a1"),
			}),
			"v-a1",
		),

		// nsB
		kv.NewEntry(
			concat([][]byte{
				singleB('d'),
				marshalID(2),
				bs("k-b1"),
			}),
			"v-b1",
		),

		// index records

		// nsA
		kv.NewEntry(
			concat([][]byte{
				singleB('i'),
				b64("A"),
			}),
			lo.Must(marshalMeta(&proto.NamespaceMeta{Id: 1})),
		),

		// nsB
		kv.NewEntry(
			concat([][]byte{
				singleB('i'),
				b64("B"),
			}),
			lo.Must(marshalMeta(&proto.NamespaceMeta{Id: 2})),
		),
	}

	r.Equal(
		initialRecords,
		getEntries(kvdb),
	)

	numCleanedUp, err := db.CleanupEmptyNamespaces()
	r.NoError(err)
	r.Equal(0, numCleanedUp)

	r.Equal(
		initialRecords,
		getEntries(kvdb),
	)

	deleteEntries(nsB, "k-b1")

	r.Equal(
		[]*kv.Entry{
			// data records

			// nsA
			kv.NewEntry(
				concat([][]byte{
					singleB('d'),
					marshalID(1),
					bs("k-a1"),
				}),
				"v-a1",
			),

			// * nsB record is gone

			// index records

			// nsA
			kv.NewEntry(
				concat([][]byte{
					singleB('i'),
					b64("A"),
				}),
				lo.Must(marshalMeta(&proto.NamespaceMeta{Id: 1})),
			),

			// nsB
			kv.NewEntry(
				concat([][]byte{
					singleB('i'),
					b64("B"),
				}),
				lo.Must(marshalMeta(&proto.NamespaceMeta{Id: 2})),
			),
		},
		getEntries(kvdb),
	)

	numCleanedUp, err = db.CleanupEmptyNamespaces()
	r.NoError(err)
	r.Equal(1, numCleanedUp)

	r.Equal(
		[]*kv.Entry{
			// data records

			// nsA
			kv.NewEntry(
				concat([][]byte{
					singleB('d'),
					marshalID(1),
					bs("k-a1"),
				}),
				"v-a1",
			),

			// * nsB data record is gone

			// index records

			// nsA
			kv.NewEntry(
				concat([][]byte{
					singleB('i'),
					b64("A"),
				}),
				lo.Must(marshalMeta(&proto.NamespaceMeta{Id: 1})),
			),

			// * nsB namespace record is gone
		},
		getEntries(kvdb),
	)
}

func TestSequence(t *testing.T) {
	r := require.New(t)

	kvdb, cleanup, err := tmpdb.New()
	defer cleanup()
	r.NoError(err)

	db, err := New(kvdb)
	r.NoError(err)

	nsA := db.Namespace(bs("A"))
	nsB := db.Namespace(bs("B"))

	// check sequence name generation
	seqName := nsA.Namespace(bs("C")).getSequenceName(bs("x"))
	r.Equal(
		concat([][]byte{
			b64("A"),
			singleB(':'),
			b64("C"),
			singleB(':'),
			b64("x"),
		}),
		seqName,
	)

	// check sequences namespaced correctly (no tx)

	seqA, err := nsA.GetSequence(bs("k"), 100)
	r.NoError(err)

	nextA, err := seqA.Next(nil)
	r.NoError(err)
	r.Equal(uint64(1), nextA)

	seqB, err := nsB.GetSequence(bs("k"), 100)
	r.NoError(err)

	nextB, err := seqB.Next(nil)
	r.NoError(err)
	r.Equal(uint64(1), nextB)

	// check sequences namespaced correctly (with tx)

	err = nsA.Update(func(tx kv.RWTransaction) error {
		nextA, err = seqA.Next(tx)
		r.NoError(err)
		r.Equal(uint64(2), nextA)

		return nil
	})
	r.NoError(err)
}

func TestCopy(t *testing.T) {
	// test for various batchSize's
	for batchSize := 0; batchSize <= 7; batchSize++ {
		t.Run(fmt.Sprintf("batchSize=%v", batchSize), func(t *testing.T) {
			r := require.New(t)

			// init src and dst DBs

			// src
			kvdbSrc, cleanup, err := tmpdb.New()
			defer cleanup()
			r.NoError(err)

			dbSrc, err := New(kvdbSrc)
			r.NoError(err)

			// dst
			kvdbDst, cleanup, err := tmpdb.New()
			defer cleanup()
			r.NoError(err)

			dbDst, err := New(kvdbDst)
			r.NoError(err)

			// fill in some namespaces and records in the src DB

			nowTS := uint64(time.Now().Unix() + 1000)

			err = dbSrc.
				Namespace(bs("A")).
				MultiUpdate(func(tx *RWTransaction) error {
					err := tx.Set(kv.NewEntry("A-k1", "A-v1"))
					r.NoError(err)

					err = tx.Set(kv.NewEntry("A-k2-ttl", "A-v2-ttl").WithExpiresAt(nowTS + 1))
					r.NoError(err)

					return nil
				})
			r.NoError(err)

			err = dbSrc.
				Namespace(bs("B")).
				MultiUpdate(func(tx *RWTransaction) error {
					err := tx.Set(kv.NewEntry("B-k1", "B-v1"))
					r.NoError(err)

					err = tx.
						Namespace(bs("C")).
						Set(kv.NewEntry("B-C-k1-ttl", "B-C-v1-ttl").WithExpiresAt(nowTS + 2))
					r.NoError(err)

					return nil
				})
			r.NoError(err)

			// do the copying

			stats, err := dbSrc.CopyTo(dbDst, batchSize)
			r.NoError(err)

			r.Equal(
				&CopyStats{
					NumNamespaces:  3,
					NumDataEntries: 4,
				},
				stats,
			)

			// compare the DBs

			err = dbDst.Namespace(bs("A")).
				MultiView(func(tx *ReadTransaction) error {
					e, err := tx.Get(bs("A-k1"))
					r.NoError(err, "A-k1")
					r.Equal(
						kv.NewEntry("A-k1", "A-v1"),
						e,
					)

					e, err = tx.Get(bs("A-k2-ttl"))
					r.NoError(err, "A-k2-ttl")
					r.Equal(
						kv.NewEntry("A-k2-ttl", "A-v2-ttl").WithExpiresAt(nowTS+1),
						e,
					)

					return nil
				})
			r.NoError(err)

			err = dbDst.Namespace(bs("B")).
				MultiView(func(tx *ReadTransaction) error {
					e, err := tx.Get(bs("B-k1"))
					r.NoError(err, "B-k1")
					r.Equal(
						kv.NewEntry("B-k1", "B-v1"),
						e,
					)

					e, err = tx.
						Namespace(bs("C")).
						Get(bs("B-C-k1-ttl"))
					r.NoError(err, "B-C-k1-ttl")
					r.Equal(
						kv.NewEntry("B-C-k1-ttl", "B-C-v1-ttl").WithExpiresAt(nowTS+2),
						e,
					)

					return nil
				})
			r.NoError(err)
		})
	}
}

func TestNSMetaCaching(t *testing.T) {
	t.Run("populating on write", func(t *testing.T) {
		r := require.New(t)

		kvdb, cleanup, err := tmpdb.New()
		defer cleanup()
		r.NoError(err)

		nsdb1, err := New(kvdb)
		r.NoError(err)

		r.Equal(0, int(nsdb1.nsCacheHits))
		r.Equal(0, int(nsdb1.nsCacheMisses))

		err = nsdb1.
			Namespace(bs("A")).
			View(func(tx kv.ReadTransaction) error {
				_, err := tx.Get(bs("k1"))
				r.ErrorIs(err, kv.ErrNotFound)

				_, err = tx.Get(bs("k1"))
				r.ErrorIs(err, kv.ErrNotFound)

				_, err = tx.Get(bs("k2"))
				r.ErrorIs(err, kv.ErrNotFound)

				return nil
			})
		r.NoError(err)

		r.Equal(0, int(nsdb1.nsCacheHits))
		r.Equal(3, int(nsdb1.nsCacheMisses))

		err = nsdb1.
			Namespace(bs("A")).
			Update(func(tx kv.RWTransaction) error {
				err := tx.Set(kv.NewEntry("k1", "v1"))
				r.NoError(err)

				return nil
			})
		r.NoError(err)

		r.Equal(0, int(nsdb1.nsCacheHits))
		r.Equal(4, int(nsdb1.nsCacheMisses))
		r.Equal(1, nsdb1.nsCache.Len())

		err = nsdb1.
			Namespace(bs("A")).
			Update(func(tx kv.RWTransaction) error {
				err := tx.Set(kv.NewEntry("k1", "v1"))
				r.NoError(err)

				return nil
			})
		r.NoError(err)

		r.Equal(1, int(nsdb1.nsCacheHits))
		r.Equal(4, int(nsdb1.nsCacheMisses))
		r.Equal(1, nsdb1.nsCache.Len())

		err = nsdb1.
			Namespace(bs("A")).
			View(func(tx kv.ReadTransaction) error {
				_, err := tx.Get(bs("k1"))
				r.NoError(err)

				return nil
			})
		r.NoError(err)

		r.Equal(2, int(nsdb1.nsCacheHits))
		r.Equal(4, int(nsdb1.nsCacheMisses))
		r.Equal(1, nsdb1.nsCache.Len())
	})

	t.Run("populating on read (reopen db)", func(t *testing.T) {
		r := require.New(t)

		kvdb, cleanup, err := tmpdb.New()
		defer cleanup()
		r.NoError(err)

		nsdb1, err := New(kvdb)
		r.NoError(err)

		r.Equal(0, int(nsdb1.nsCacheHits))
		r.Equal(0, int(nsdb1.nsCacheMisses))
		r.Equal(0, nsdb1.nsCache.Len())

		err = nsdb1.
			Namespace(bs("A")).
			Update(func(tx kv.RWTransaction) error {
				err := tx.Set(kv.NewEntry("k1", "v1"))
				r.NoError(err)

				return nil
			})
		r.NoError(err)

		r.Equal(0, int(nsdb1.nsCacheHits))
		r.Equal(1, int(nsdb1.nsCacheMisses))
		r.Equal(1, nsdb1.nsCache.Len())

		nsdb2, err := New(kvdb)
		r.NoError(err)

		r.Equal(0, int(nsdb2.nsCacheHits))
		r.Equal(0, int(nsdb2.nsCacheMisses))
		r.Equal(0, nsdb2.nsCache.Len())

		err = nsdb2.
			Namespace(bs("A")).
			View(func(tx kv.ReadTransaction) error {
				_, err := tx.Get(bs("k1"))
				r.NoError(err)

				_, err = tx.Get(bs("k1"))
				r.NoError(err)

				return nil
			})
		r.NoError(err)

		err = nsdb2.
			Namespace(bs("A")).
			View(func(tx kv.ReadTransaction) error {
				_, err := tx.Get(bs("k1"))
				r.NoError(err)

				return nil
			})
		r.NoError(err)

		r.Equal(2, int(nsdb2.nsCacheHits))
		r.Equal(1, int(nsdb2.nsCacheMisses))
		r.Equal(1, nsdb2.nsCache.Len())
	})

	t.Run("cleanup empty namespaces", func(t *testing.T) {
		r := require.New(t)

		kvdb, cleanup, err := tmpdb.New()
		defer cleanup()
		r.NoError(err)

		nsdb1, err := New(kvdb)
		r.NoError(err)

		r.Equal(0, int(nsdb1.nsCacheHits))
		r.Equal(0, int(nsdb1.nsCacheMisses))
		r.Equal(0, nsdb1.nsCache.Len())

		err = nsdb1.
			Namespace(bs("A")).
			MultiUpdate(func(tx *RWTransaction) error {
				err := tx.
					Namespace(bs("A")).
					Set(kv.NewEntry("k1", "v1"))
				r.NoError(err)

				err = tx.
					Namespace(bs("A")).
					Set(kv.NewEntry("k1", "v1"))
				r.NoError(err)

				err = tx.
					Namespace(bs("B")).
					Set(kv.NewEntry("k1", "v1"))
				r.NoError(err)

				return nil
			})
		r.NoError(err)

		r.Equal(1, int(nsdb1.nsCacheHits))
		r.Equal(2, int(nsdb1.nsCacheMisses))
		r.Equal(2, nsdb1.nsCache.Len())

		num, err := nsdb1.CleanupEmptyNamespaces()
		r.Equal(0, num)
		r.NoError(err)

		r.Equal(2, nsdb1.nsCache.Len())

		err = nsdb1.
			Namespace(bs("A")).
			MultiUpdate(func(tx *RWTransaction) error {
				err := tx.
					Namespace(bs("B")).
					Delete(bs("k1"))
				r.NoError(err)

				return nil
			})
		r.NoError(err)

		r.Equal(2, nsdb1.nsCache.Len())

		num, err = nsdb1.CleanupEmptyNamespaces()
		r.Equal(1, num)
		r.NoError(err)

		r.Equal(1, nsdb1.nsCache.Len())
	})

	t.Run("rollback cache updates transactional", func(t *testing.T) {
		r := require.New(t)

		kvdb, cleanup, err := tmpdb.New()
		defer cleanup()
		r.NoError(err)

		nsdb1, err := New(kvdb)
		r.NoError(err)

		r.Equal(0, int(nsdb1.nsCacheHits))
		r.Equal(0, int(nsdb1.nsCacheMisses))
		r.Equal(0, nsdb1.nsCache.Len())

		err = nsdb1.
			Namespace(bs("A")).
			MultiUpdate(func(tx *RWTransaction) error {
				err := tx.
					Namespace(bs("A")).
					Set(kv.NewEntry("k1", "v1"))
				r.NoError(err)

				err = tx.
					Namespace(bs("A")).
					Set(kv.NewEntry("k1", "v1"))
				r.NoError(err)

				err = tx.
					Namespace(bs("B")).
					Set(kv.NewEntry("k1", "v1"))
				r.NoError(err)

				return fmt.Errorf("fail, rollback please")
			})
		r.Error(err)
		r.ErrorContains(err, "rollback please")

		r.Equal(0, int(nsdb1.nsCacheHits))
		r.Equal(0, int(nsdb1.nsCacheMisses))
		r.Equal(0, nsdb1.nsCache.Len())
	})
}

func insertEntries(kvdb kv.Database, entries ...*kv.Entry) {
	lo.Must0(kvdb.Update(func(tx kv.RWTransaction) error {
		for _, e := range entries {
			err := tx.Set(e)
			if err != nil {
				return err
			}
		}

		return nil
	}))
}

func deleteEntries[K ~[]byte | string](kvdb kv.Database, keys ...K) {
	lo.Must0(kvdb.Update(func(tx kv.RWTransaction) error {
		for _, k := range keys {
			err := tx.Delete([]byte(k))
			if err != nil {
				return err
			}
		}

		return nil
	}))
}

func getEntries(kvdb kv.Database) []*kv.Entry {
	res := []*kv.Entry{}
	lo.Must0(kvdb.View(func(tx kv.ReadTransaction) error {
		return tx.ScanFromPrefix(nil, kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
			res = append(res, e)
			return true, nil
		}))
	}))

	return res
}

func bs(skey string) []byte {
	return []byte(skey)
}

type strEntry struct {
	k         string
	v         string
	expiresAt uint64
}

func b64[T []byte | string](x T) []byte {
	enc := base64.StdEncoding
	buf := make([]byte, enc.EncodedLen(len(x)))
	enc.Encode(buf, []byte(x))
	return buf
}
