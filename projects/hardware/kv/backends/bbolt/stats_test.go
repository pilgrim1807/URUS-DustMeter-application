package bbolt

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/kv"
)

func TestStatsString(t *testing.T) {
	r := require.New(t)

	timeNow, _ := mkTimeMachine()

	db, cleanup := mustMkLocalTestDB(t, timeNow)
	defer cleanup()

	err := db.Update(func(tx kv.RWTransaction) error {
		r.NoError(tx.Set(kv.NewEntry("k1", "v1").WithExpiresAt(234234)))
		r.NoError(tx.Set(kv.NewEntry("k2", "v2")))
		r.NoError(tx.Set(kv.NewEntry("k23423423", "v24534534534534")))

		return nil
	})
	r.NoError(err)

	stats, err := db.StatsString(123)
	r.NoError(err)

	fmt.Println(stats)
}
