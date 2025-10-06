package nsdb

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/kv"
	"urus.city/projects/hardware/kv/testutils/tmpdb"
)

func TestStatsString(t *testing.T) {
	r := require.New(t)

	kvdb, cleanup, err := tmpdb.New()
	defer cleanup()
	r.NoError(err)

	db, err := New(kvdb)
	r.NoError(err)

	err = db.Namespace(bs("root")).MultiUpdate(func(tx *RWTransaction) error {
		r.NoError(tx.Set(kv.NewEntry("root-k01", "1")))

		sub1 := tx.Namespace(bs("sub1"))
		r.NoError(sub1.Set(kv.NewEntry("sub1-k01", "3")))
		r.NoError(sub1.Set(kv.NewEntry("sub1-k02", "4")))

		sub2 := tx.Namespace(bs("sub2"))
		r.NoError(sub2.Set(kv.NewEntry("sub2-k01", "5")))
		r.NoError(sub2.Set(kv.NewEntry("sub2-k02", "6")))
		r.NoError(sub2.Set(kv.NewEntry("sub2-k03", "7")))
		r.NoError(sub2.Set(kv.NewEntry("sub2-k04", "8")))

		return nil
	})
	r.NoError(err)

	stats, err := db.StatsString()
	r.NoError(err)

	// just print
	fmt.Println(stats)
}
