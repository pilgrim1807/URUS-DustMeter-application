package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/kv/tsdb"
	"urus.city/projects/hardware/pull/api/serializers"
	"urus.city/projects/hardware/pull/tsdbregistry"
)

func TestRangeScalarReadings(t *testing.T) {
	r := require.New(t)

	tsdbRegistry := initRegistry(t)

	tsd, err := tsdbRegistry.ExposeDatabase(tsdbregistry.ExposedTSDBParams[float64]{
		Name: "urus_sink",
		// NB: we're testing using the default serializer
		TSSerializer: &serializers.DefaultSerializer{},
	})
	r.NoError(err)

	err = tsd.InsertBulk([]tsdb.BulkItem[float64]{
		{
			Metric: "chan01",
			Reading: tsdb.Reading[float64]{
				TimestampMS: 50e3,
				Value:       1,
			},
		},
		{
			Metric: "chan01",
			Reading: tsdb.Reading[float64]{
				TimestampMS: 100e3,
				Value:       2,
			},
		},
		{
			Metric: "chan01",
			Reading: tsdb.Reading[float64]{
				TimestampMS: 150e3,
				Value:       3,
			},
		},
		{
			Metric: "chan01",
			Reading: tsdb.Reading[float64]{
				TimestampMS: 200e3,
				Value:       1,
			},
		},
	})
	r.NoError(err)

	e := initServer(t, Config{
		ScalarDatabases: tsdbRegistry.ListDatabases(),
		Token:           "testTOKEN",
	})

	// with data
	e.GET("/readings").
		WithQuery("sink", "urus_sink").
		WithQuery("channel", "chan01").
		WithQuery("from", 100).
		WithQuery("to", 200).
		WithHeader("Authorization", "Bearer testTOKEN").
		Expect().
		Status(http.StatusOK).
		JSON().
		// NB: we're testing using the default serializer
		IsEqual(json.RawMessage(`{"readings": [ [100000, 2], [150000, 3] ]}`))

	// no data for the channel
	e.GET("/readings").
		WithQuery("sink", "urus_sink").
		WithQuery("channel", "NONEXIST").
		WithQuery("from", 100).
		WithQuery("to", 200).
		WithHeader("Authorization", "Bearer testTOKEN").
		Expect().
		Status(http.StatusOK).
		JSON().
		// NB: we're testing using the default serializer
		IsEqual(json.RawMessage(`{"readings": []}`))

	// nonexistent sink
	e.GET("/readings").
		WithQuery("sink", "NONEXIST").
		WithQuery("channel", "chan0123").
		WithQuery("from", 100).
		WithQuery("to", 200).
		WithHeader("Authorization", "Bearer testTOKEN").
		Expect().
		Status(http.StatusNotFound).
		JSON().Object().
		Value("message").String().
		Contains("sink with name 'NONEXIST' is not exposed")

	// bad query params
	e.GET("/readings").
		WithHeader("Authorization", "Bearer testTOKEN").
		Expect().
		Status(http.StatusBadRequest).
		JSON().Object().
		Value("message").String().
		Contains("channel: cannot be blank").
		Contains("from: must be no less than 0").
		Contains("to: must be no less than 0")

	// bad query params 2
	e.GET("/readings").
		WithQuery("sink", "NONEXIST").
		WithQuery("channel", "chan0123").
		WithQuery("from", 200).
		WithQuery("to", 100).
		WithHeader("Authorization", "Bearer testTOKEN").
		Expect().
		Status(http.StatusBadRequest).
		JSON().Object().
		Value("message").String().
		Contains("from: must be less than 100").
		Contains("to: must be greater than 200")

	// without auth header
	e.GET("/readings").
		Expect().
		Status(http.StatusUnauthorized)

	// with invalid token
	e.GET("/readings").
		WithHeader("Authorization", "Bearer WTF").
		Expect().
		Status(http.StatusUnauthorized)
}
