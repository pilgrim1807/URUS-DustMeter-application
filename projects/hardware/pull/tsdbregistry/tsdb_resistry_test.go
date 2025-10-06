package tsdbregistry

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/serde"
	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	"urus.city/projects/hardware/kv/nsdb"
	"urus.city/projects/hardware/kv/testutils/tmpdb"
	"urus.city/projects/hardware/kv/tsdb"
)

func TestRegistry(t *testing.T) {
	r := require.New(t)

	db, cleanup, err := tmpdb.New()
	defer cleanup()
	r.NoError(err)

	ndb, err := nsdb.New(db)
	r.NoError(err)

	root := ndb.Namespace([]byte("root_ns"))

	reg, err := New(Params[float64]{
		RootDB: root,
		SerDe:  &serde.Float64{},
	})
	r.NoError(err)

	edb1, err := reg.ExposeDatabase(ExposedTSDBParams[float64]{
		Name:         "db1",
		TSSerializer: &testTSSer{},
	})
	r.NoError(err)

	// by reading from this we'll ensure we constructed the 'db1' database correclty
	edb1Exp := tsdb.NewFloat64DB(
		root.Namespace([]byte("db1")),
	)

	edb2, err := reg.ExposeDatabase(ExposedTSDBParams[float64]{
		Name:         "db2",
		TSSerializer: &testTSSer{},
	})
	r.NoError(err)

	// by reading from this we'll ensure we constructed the 'db2' database correclty
	edb2Exp := tsdb.NewFloat64DB(
		root.Namespace([]byte("db2")),
	)

	// check that if we write into same-named metrics in
	// different databases, there's no collision/overwriting
	err = insertPoint(edb1, "a", 10, 100)
	r.NoError(err)

	err = insertPoint(edb2, "a", 10, 200)
	r.NoError(err)

	x, err := getPoint(edb1, "a", 10)
	r.NoError(err)
	r.Equal(100.0, x)
	x, err = getPoint(edb1Exp, "a", 10)
	r.NoError(err)
	r.Equal(100.0, x)

	x, err = getPoint(edb2, "a", 10)
	r.NoError(err)
	r.Equal(200.0, x)
	x, err = getPoint(edb2Exp, "a", 10)
	r.NoError(err)
	r.Equal(200.0, x)

	// test ListDatabases
	edbs := reg.ListDatabases()
	r.Len(edbs, 2)

	r.Equal(
		ExposedTSDBParams[float64]{
			Name:         "db1",
			TSSerializer: &testTSSer{},
		},
		edbs[0].Params,
	)
	r.Equal(
		ExposedTSDBParams[float64]{
			Name:         "db2",
			TSSerializer: &testTSSer{},
		},
		edbs[1].Params,
	)

	x, err = getPoint(edbs[0].TSDB, "a", 10)
	r.NoError(err)
	r.Equal(100.0, x)

	x, err = getPoint(edbs[1].TSDB, "a", 10)
	r.NoError(err)
	r.Equal(200.0, x)

	// and now the error cases
	// invalid params
	_, err = reg.ExposeDatabase(ExposedTSDBParams[float64]{
		Name:         "",
		TSSerializer: nil,
	})
	r.Error(err)
	r.ErrorContains(err, "Name: cannot be blank")
	r.ErrorContains(err, "TSSerializer: cannot be blank")

	// trying to reuse an already taken name
	_, err = reg.ExposeDatabase(ExposedTSDBParams[float64]{
		Name:         "db1",
		TSSerializer: &testTSSer{},
	})
	r.Error(err)
	r.ErrorContains(err, "database 'db1' already exists")

	// bad params in registry constructor
	_, err = New(Params[float64]{
		RootDB: nil,
		SerDe:  nil,
	})
	r.Error(err)
	r.ErrorContains(err, "RootDB: cannot be blank")
	r.ErrorContains(err, "SerDe: cannot be blank")
}

type testTSSer struct{}

func (*testTSSer) SerializeJSON([]tsdb.Reading[float64]) (json.RawMessage, error) {
	panic("not implemented")
}

func insertPoint(db *tsdb.Database[float64], metric string, ts tsms.TimestampMS, val float64) error {
	return db.InsertBulk([]tsdb.BulkItem[float64]{
		{
			Metric: metric,
			Reading: tsdb.Reading[float64]{
				TimestampMS: ts,
				Value:       val,
			},
		},
	})
}

func getPoint(db *tsdb.Database[float64], metric string, ts tsms.TimestampMS) (float64, error) {
	rs, err := db.RangeReadings(metric, tsdb.NewClosedRange(ts, ts))
	if err != nil {
		return 0, err
	}
	if len(rs) == 0 {
		return 0, fmt.Errorf("point not found: %v@%v", metric, ts)
	}

	return rs[0].Value, nil
}
