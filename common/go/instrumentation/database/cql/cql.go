package cql

import (
	"context"
	"strings"
	"time"

	"github.com/gocql/gocql"
	"go.opencensus.io/stats"
	"go.opencensus.io/tag"
	"go.opencensus.io/trace"
)

const (
	CQLStmtAttribute     = "cql.stmt"
	CQLIterRowsAttribute = "cql.iter_rows"
	CQLKeyspaceAttribute = "cql.keyspace"
	CQLErrorAttribute    = "cql.error"
)

type observer struct {
	span *trace.Span
	ctx  context.Context
}

type InstrumentedSession struct {
	*gocql.Session
}

func InstrumentSession(gs *gocql.Session) *InstrumentedSession {
	return &InstrumentedSession{Session: gs}
}

func (s *InstrumentedSession) QueryContext(ctx context.Context, stmt string, values ...interface{}) *gocql.Query {
	initialCtx := ctx

	ctx, span := trace.StartSpan(ctx, spanNameFromStmt(stmt))
	ctx, _ = tag.New(ctx, tag.Upsert(Stmt, stmt))

	q := s.Session.Query(stmt, values...).WithContext(ctx)

	return q.Observer(&observer{span: span, ctx: initialCtx})
}

func (o *observer) ObserveQuery(_ context.Context, oq gocql.ObservedQuery) {
	// TODO: decide what to do with multiple attempts

	ctx := o.ctx

	o.span.AddAttributes(trace.StringAttribute(CQLKeyspaceAttribute, oq.Keyspace))
	o.span.AddAttributes(trace.StringAttribute(CQLStmtAttribute, oq.Statement))
	o.span.AddAttributes(trace.Int64Attribute(CQLIterRowsAttribute, int64(oq.Rows)))

	if oq.Err != nil {
		o.span.AddAttributes(trace.StringAttribute(CQLErrorAttribute, oq.Err.Error()))
	}

	reqCount := RequestCount.M(1)
	lat := QueryLatency.M(float64(oq.End.Sub(oq.Start)) / float64(time.Millisecond))

	stats.Record(ctx, lat, reqCount, RowsCountDistribution.M(int64(oq.Rows)))

	o.span.End()

	_, o.span = trace.StartSpan(ctx, spanNameFromStmt(oq.Statement))
}

func spanNameFromStmt(stmt string) string {
	if len(stmt) < 6 {
		return "cql-bad-stmt"
	}
	if strings.ToLower(stmt[:6]) == "select" {
		return "cql-query"
	}

	return "cql-exec"
}
