package server

import (
	"net/http/httptest"
	"testing"

	httpexpect "github.com/gavv/httpexpect/v2"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/serde"
	"urus.city/projects/hardware/kv/nsdb"
	"urus.city/projects/hardware/kv/testutils/tmpdb"
	"urus.city/projects/hardware/pull/tsdbregistry"
)

func initRegistry(t *testing.T) *tsdbregistry.Registry[float64] {
	r := require.New(t)

	kvdb, cleanup, err := tmpdb.New()
	t.Cleanup(func() {
		cleanup()
	})
	r.NoError(err)

	ndb, err := nsdb.New(kvdb)
	r.NoError(err)

	tsdbRegistry, err := tsdbregistry.New(tsdbregistry.Params[float64]{
		RootDB: ndb.Namespace([]byte("test")),
		SerDe:  &serde.Float64{},
	})
	r.NoError(err)

	return tsdbRegistry
}

func initServer(t *testing.T, cfg Config) *httpexpect.Expect {
	r := require.New(t)

	srv, err := New(cfg)
	r.NoError(err)

	httpSrv := httptest.NewServer(srv)
	t.Cleanup(httpSrv.Close)

	e := httpexpect.WithConfig(httpexpect.Config{
		BaseURL:  httpSrv.URL,
		Reporter: httpexpect.NewRequireReporter(t),
		Printers: []httpexpect.Printer{
			httpexpect.NewCompactPrinter(t),
			httpexpect.NewDebugPrinter(t, true),
		},
	})

	return e
}
