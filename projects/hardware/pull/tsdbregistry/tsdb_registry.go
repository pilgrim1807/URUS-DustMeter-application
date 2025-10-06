package tsdbregistry

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"golang.org/x/exp/slices"

	"urus.city/projects/hardware/common/go/serde"
	"urus.city/projects/hardware/kv/nsdb"
	"urus.city/projects/hardware/kv/tsdb"
	"urus.city/projects/hardware/pull/api"
)

// Registry is a collection of namespaced TSDBs with the same value type
// and their exposure parameters (name and JSON serializer).
// It ensures that each database has a unique name, and that name is
// then used to create individual per-database namespaces.
//
// It's supposed to be used in a builder-like fashion: you pass it to someone
// who makes calls to `ExposeDatabase` on it (in our case it would be the
// main controller config parser), and when that someone is done with adding
// databases, you can get the resulting list with `ListDatabases` (and, in our
// case, pass it to the API server).
type Registry[T any] struct {
	params Params[T]

	exposedDBs []ExposedTSDB[T]
}

// Params is passed to `New` to configure `Registry`.
type Params[T any] struct {
	// RootDB is the root namespace on top of which `Registry` will construct
	// (sub)namespaced databases and time series databases on top of those.
	RootDB *nsdb.Namespace

	// SerDe specifies which [de]serializer to use for the time series
	// databases.
	SerDe serde.SerDe[T]
}

// Validate ...
func (p Params[T]) Validate() error {
	return validation.ValidateStruct(&p,
		validation.Field(&p.RootDB, validation.Required),
		validation.Field(&p.SerDe, validation.Required),
	)
}

// ExposedTSDB represents a namespaced TSDB and its exposure parameters.
// Returned by `ListDatabases`.
type ExposedTSDB[T any] struct {
	Params ExposedTSDBParams[T]
	TSDB   *tsdb.Database[T]
}

// ExposedTSDBParams represents a namespaced TSDB's exposure parameters.
type ExposedTSDBParams[T any] struct {
	Name         string
	TSSerializer api.TSSerializer[T]
}

// Validate ...
func (p ExposedTSDBParams[T]) Validate() error {
	return validation.ValidateStruct(&p,
		validation.Field(&p.Name, validation.Required),
		validation.Field(&p.TSSerializer, validation.Required),
	)
}

// New constructs a new `Registry`.
func New[T any](params Params[T]) (*Registry[T], error) {
	if err := params.Validate(); err != nil {
		return nil, errors.Wrapf(err, "invalid params")
	}

	return &Registry[T]{
		params: params,
	}, nil
}

// ExposeDatabase add a TSDB and its exposure params to the collection.
// The TSDB is created on top of the root DB namespaced with a name from
// `ExposedTSDBParams`.
func (r *Registry[T]) ExposeDatabase(dbParams ExposedTSDBParams[T]) (*tsdb.Database[T], error) {
	if err := dbParams.Validate(); err != nil {
		return nil, errors.Wrapf(err, "invalid params")
	}
	_, exists := lo.Find(r.exposedDBs, func(db ExposedTSDB[T]) bool {
		return db.Params.Name == dbParams.Name
	})
	if exists {
		return nil, fmt.Errorf("database '%v' already exists", dbParams.Name)
	}

	namespacedDB := r.params.RootDB.Namespace([]byte(dbParams.Name))

	newTSDB := tsdb.New(namespacedDB, r.params.SerDe)
	r.exposedDBs = append(r.exposedDBs, ExposedTSDB[T]{
		Params: dbParams,
		TSDB:   newTSDB,
	})

	return newTSDB, nil
}

// ListDatabases lists all exposed TSDBs and their params.
func (r *Registry[T]) ListDatabases() []ExposedTSDB[T] {
	return slices.Clone(r.exposedDBs)
}
