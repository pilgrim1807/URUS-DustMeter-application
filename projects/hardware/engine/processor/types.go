package processor

import (
	"context"
	"hash"
	"time"

	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// Provider creates Processor instances and contains some metadata.
type Provider interface {
	// NewProcessor creates a processor using internal parameters and parameters
	// from a passed context. Along with a processor, it returns its output schema.
	// Implementors of this method must check the schema passed in the Context,
	// modify the context accordingly and pass it to the children if neccessary.
	NewProcessor(Context) (Processor, []schema.ChannelWithSyncGroups, error)

	// HashableParams must return all params which influence the computation
	// of the processor's results. It's used for computation of hash paths
	// in the processor topology. Which is, in turn, used to invalidate persistent
	// storage keys.
	HashableParams() hashable.Hashable

	// Name is used to identify provider/processor for logging and debugging
	// purposes.
	Name() string
}

// Processor takes data, processes it and returns the processed data.
type Processor interface {
	Process(context.Context, *data.ImmutableData) ([]*data.ImmutableData, error)
}

// Sink is used by the Sink processor for outputting data outside. It's like
// a processor, but doesn't return any data.
// Also it must know how to check input schema.
type Sink interface {
	Process(context.Context, *data.ImmutableData) error
	CheckSchema(inputSchema []schema.ChannelWithSyncGroups) (err error)
}

// AggregateProvider is used by the Window processor to create Aggregate
// instances when a new window is started.
// Most implementors will be stateless.
type AggregateProvider interface {
	// NewAggregate create a new Aggregate instanse.
	NewAggregate() Aggregate

	// CheckSchema checks if the input schema is ok and returns the output schema.
	CheckSchema(inputSchema []schema.ChannelWithSyncGroups) (outputSchema []schema.ChannelWithSyncGroups, err error)

	// HashableParams must return all params which influence the computation
	// of the aggregate's results.
	HashableParams() hashable.Hashable

	// Name is used to identify provider for logging and debugging
	// purposes.
	Name() string
}

// Aggregate is created in the Window processor by calling an AggregateProvider.
// It's like a state of one particular window. It's updated as new data keeps
// coming to the current window, and is disposed after the window is closed.
// Stateful by design.
type Aggregate interface {
	// Update is called by the processor when there's new data.
	Update(data.Values)
	// CurrentValues dumps the current state as data.Values.
	// Called by the processor when the window is closed.
	CurrentValues() data.Values

	// MarshalState marhsals internal state.
	MarshalState() ([]byte, error)
	// UnmarshalState unmarshals internal state.
	UnmarshalState([]byte) error
}

// Context is passed to a Provider's NewProcessor method.
// It contains useful information about the environtent in which
// a processor is being built.
type Context interface {
	// AddTopologyPathStep adds information about the location of a processor
	// in a processor tree. Usually only the flow control processors (Pipeline,
	// Fanout) call it.
	// This information is used to make logging and errors more informative (see
	// Logger() and ContextualizeError() methods).
	AddTopologyPathStep(string) Context

	// AddHashPathStep adds a step to the hash path. This hash path is used to
	// make stores (returned by Store()) correctly prefixed, so there
	AddHashPathStep(hashable.Hashable) Context

	// PathHashable returns the current hash path as a hashable.
	PathHashable() hashable.Hashable

	// WithSchema sets the context's current schema.
	WithSchema([]schema.ChannelWithSyncGroups) Context

	// CurrentSchema returns the context's current schema.
	CurrentSchema() []schema.ChannelWithSyncGroups

	// Store returns a Store instance which is scoped by the current hash path.
	// There're two purposes of it being scoped by a hash path:
	//
	// 1. No key collisions. Each processor has it's own key space.
	//
	// 2. Convenient invalidation of a saved state. If the path changes, the processor
	// would see a clear key space and start from scratch.
	//
	// It's used by stateful processors (such as Window) to keep their state.
	Store() Store

	// ExprEnvClone returns an expression execution evironment containing the
	// conventional fields along with some standard math functions and consts.
	// It returns a clone because `ExprEnv` is a mutable structure and the
	// consumers would want to mutate it with `SetData`.
	ExprEnvClone() ExprEnv

	// Logger returns a logger, which has information about the location
	// of a processor in a processor tree. When logging with it, it will
	// print the topology path.
	Logger() log.FieldLogger

	// ContextualizeError adds error context of type *ErrorContext (see errctx
	// package) to a given error. It contains information about the location of
	// a processor in a processor tree.
	ContextualizeError(error) error

	// Depth returns the current topology path's length.
	// Used for logging indented messages.
	Depth() int
}

// Store is a key-value state store used by stateful processors.
type Store interface {
	Get(string) ([]byte, bool, error)
	Put(string, []byte, time.Duration) error
}

// ErrorContext is the type attached as an error context to errors
// produces with Context's ContextualizeError().
type ErrorContext struct {
	ProcPath string
}

type hashStrategy interface {
	NewHash() hash.Hash
}
