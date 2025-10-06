package processor

import (
	"encoding/hex"
	"strings"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"golang.org/x/exp/slices"

	"urus.city/projects/hardware/common/go/errctx"
	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

type processorContext struct {
	schema        []schema.ChannelWithSyncGroups
	topologyPath  topologyPath
	hashPath      hashPath
	baseStore     Store
	prefixedStore Store
	exprEnv       ExprEnv
	logger        log.FieldLogger
	hashStrategy  hashStrategy
}

var _ Context = (*processorContext)(nil)

// NewContext creates a new processor context.
func NewContext(store Store) Context {
	baseTopologyPath := topologyPath{}

	return &processorContext{
		topologyPath:  baseTopologyPath,
		hashPath:      hashPath{},
		baseStore:     store,
		prefixedStore: store,
		exprEnv:       NewExprEnv().Merge(exprStdFuncs),
		hashStrategy:  newSHA256HashStrategy(),
		logger:        loggerFromPath(baseTopologyPath),
	}
}

func (ktx *processorContext) AddTopologyPathStep(name string) Context {
	newCtx := *ktx

	newCtx.topologyPath = newCtx.topologyPath.AddStep(name)
	newCtx.logger = loggerFromPath(newCtx.topologyPath)

	return &newCtx
}

func (ktx *processorContext) AddHashPathStep(h hashable.Hashable) Context {
	newCtx := *ktx

	newCtx.hashPath = newCtx.hashPath.AddStep(h)
	newCtx.prefixedStore = newPrefixedStore(
		ktx.baseStore,
		hex.EncodeToString(newCtx.PathHashable().Hash(ktx.hashStrategy.NewHash)),
	)

	return &newCtx
}

func (ktx *processorContext) PathHashable() hashable.Hashable {
	return ktx.hashPath.Hashable()
}

func (ktx *processorContext) WithSchema(schema []schema.ChannelWithSyncGroups) Context {
	newCtx := *ktx

	newCtx.schema = schema

	return &newCtx
}

func (ktx *processorContext) CurrentSchema() []schema.ChannelWithSyncGroups {
	return slices.Clone(ktx.schema)
}

func (ktx *processorContext) Store() Store {
	return ktx.prefixedStore
}

func (ktx *processorContext) ExprEnvClone() ExprEnv {
	return ktx.exprEnv.Clone()
}

func (ktx *processorContext) Logger() log.FieldLogger {
	return ktx.logger
}

func (ktx *processorContext) ContextualizeError(err error) error {
	return errctx.AddContext(err, &ErrorContext{
		ProcPath: ktx.topologyPath.String(),
	})
}

func (ktx *processorContext) Depth() int {
	return ktx.topologyPath.Len()
}

func loggerFromPath(path topologyPath) log.FieldLogger {
	return log.WithFields(log.Fields{
		"sys":  "proc",
		"path": path.String(),
	})
}

func contextualizeErrorf(ktx Context, err error, format string, args ...any) error {
	return ktx.ContextualizeError(errors.Wrapf(err, format, args...))
}

type hashPath struct {
	path []hashable.Hashable
}

func (hp hashPath) AddStep(h hashable.Hashable) hashPath {
	return hashPath{
		path: append(slices.Clone(hp.path), h),
	}
}

func (hp hashPath) Hashable() hashable.Hashable {
	return hashable.OrderedList(hp.path...)
}

type topologyPath struct {
	path []string
}

func (tp topologyPath) AddStep(s string) topologyPath {
	return topologyPath{
		path: append(slices.Clone(tp.path), s),
	}
}

func (tp topologyPath) Len() int {
	return len(tp.path)
}

func (tp topologyPath) String() string {
	return strings.Join(tp.path, "/")
}
