package tsdb

import (
	"os"
	"path"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	bboltdb "go.etcd.io/bbolt"

	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	"urus.city/projects/hardware/kv/backends/bbolt"
	"urus.city/projects/hardware/kv/nsdb"
)

func TestInsertRange(t *testing.T) {
	r := require.New(t)
	db, cleanup := mkDB(t)
	defer cleanup()

	data := []BulkItem[string]{
		{
			Metric:  "a",
			Reading: Reading[string]{10, "a-10"},
		},
		{
			Metric:  "a",
			Reading: Reading[string]{13, "a-13"},
		},
		{
			Metric:  "a",
			Reading: Reading[string]{15, "a-15"},
		},
		{
			Metric:  "b",
			Reading: Reading[string]{11, "b-11"},
		},
	}

	err := db.InsertBulk(data)
	r.NoError(err)

	cases := []struct {
		name string

		metric string
		rng    Range[tsms.TimestampMS]

		exp []Reading[string]
	}{
		{
			name: "nonexisting metric",

			metric: "nonexist",
			rng:    NewClosedRange[tsms.TimestampMS](0, 1000),

			exp: []Reading[string]{},
		},
		{
			name: "doesn't intersect any",

			metric: "a",
			rng:    NewClosedRange[tsms.TimestampMS](7, 9),

			exp: []Reading[string]{},
		},
		{
			name: "point in the middle",

			metric: "a",
			rng:    NewClosedRange[tsms.TimestampMS](8, 12),

			exp: []Reading[string]{
				{10, "a-10"},
			},
		},
		{
			name: "points on the borders; inclusive",

			metric: "a",
			rng:    NewClosedRange[tsms.TimestampMS](10, 15),

			exp: []Reading[string]{
				{10, "a-10"},
				{13, "a-13"},
				{15, "a-15"},
			},
		},
		{
			name: "points on the borders; exclusive",

			metric: "a",
			rng:    NewOpenRange[tsms.TimestampMS](10, 15),

			exp: []Reading[string]{
				{13, "a-13"},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			rs, err := db.RangeReadings(tc.metric, tc.rng)
			r.NoError(err)

			r.Equal(tc.exp, rs)
		})
	}
}

func TestInsertRangeTTL(t *testing.T) {
	r := require.New(t)
	db, cleanup := mkDB(t)
	defer cleanup()

	data := []BulkItem[string]{
		{
			Metric:  "a",
			Reading: Reading[string]{10, "a-10"},
		},
		{
			Metric:  "a",
			Reading: Reading[string]{13, "a-13"},
			TTL:     2 * time.Second,
		},
	}

	err := db.InsertBulk(data)
	r.NoError(err)

	rs, err := db.RangeReadings("a", NewClosedRange[tsms.TimestampMS](0, 50))
	r.NoError(err)

	r.Equal(
		[]Reading[string]{
			{10, "a-10"},
			{13, "a-13"},
		},
		rs,
	)

	time.Sleep(3 * time.Second)

	rs, err = db.RangeReadings("a", NewClosedRange[tsms.TimestampMS](0, 50))
	r.NoError(err)

	r.Equal(
		[]Reading[string]{
			{10, "a-10"},
		},
		rs,
	)
}

func TestValidation(t *testing.T) {
	r := require.New(t)
	db, cleanup := mkDB(t)
	defer cleanup()

	// negative timestamp validation
	err := db.InsertBulk([]BulkItem[string]{
		{
			Metric:  "a",
			Reading: Reading[string]{-10, "a-10"},
		},
	})
	r.Error(err)
	r.ErrorContains(err, "invalid timestamp: '-10'")

	_, err = db.RangeReadings("a", NewClosedRange[tsms.TimestampMS](-5, 2))
	r.Error(err)
	r.ErrorContains(err, "invalid timestamp: '-5'")

	_, err = db.RangeReadings("a", NewClosedRange[tsms.TimestampMS](0, -2))
	r.Error(err)
	r.ErrorContains(err, "invalid timestamp: '-2'")
}

func mkDB(t *testing.T) (*Database[string], func()) {
	r := require.New(t)

	dir, err := os.MkdirTemp("", "bbolttest")
	r.NoError(err)

	bdb, err := bboltdb.Open(
		path.Join(dir, "data.db"),
		0o600,
		&bboltdb.Options{
			NoSync:  true,
			Timeout: 2 * time.Second,
		},
	)
	cleanup := func() {
		if bdb != nil {
			r.NoError(bdb.Close())
		}
		r.NoError(os.RemoveAll(dir))
	}
	r.NoError(err)

	kvdb, err := bbolt.New(bdb)
	r.NoError(err)

	ndb, err := nsdb.New(kvdb)
	r.NoError(err)

	db := NewStringDB(ndb.Namespace([]byte("root")))

	return db, cleanup
}
