package cql

import (
	"go.opencensus.io/stats"
	"go.opencensus.io/stats/view"
	"go.opencensus.io/tag"
)

var (
	QueryLatency = stats.Float64("cql/query/latency", "CQL query latency", stats.UnitMilliseconds)
	ExecLatency  = stats.Float64("cql/exec/latency", "CQL exec latency", stats.UnitMilliseconds)

	RowsCountDistribution = stats.Int64("cql/query/rows", "CQL rows count", stats.UnitNone)
	RequestCount          = stats.Int64("cql/request_count", "CQL requests count", stats.UnitNone)
)

var (
	Stmt, _ = tag.NewKey("sql.stmt")
)

var DefaultLatencyDistribution = view.Distribution(0, 1, 2, 3, 4, 5, 6, 8, 10, 13, 16, 20, 25, 30, 40, 50, 65, 80, 100, 130, 160, 200, 250, 300, 400, 500, 650, 800, 1000, 2000, 5000, 10000, 20000, 50000, 100000)

var (
	RequestCountView = &view.View{
		Name:        RequestCount.Name(),
		Description: RequestCount.Description(),
		Measure:     RequestCount,
		Aggregation: view.Count(),
	}

	QueryLatencyView = &view.View{
		Name:        QueryLatency.Name(),
		Description: QueryLatency.Description(),
		Measure:     QueryLatency,
		Aggregation: DefaultLatencyDistribution,
	}

	ExecLatencyView = &view.View{
		Name:        ExecLatency.Name(),
		Description: ExecLatency.Description(),
		Measure:     ExecLatency,
		Aggregation: DefaultLatencyDistribution,
	}

	RowsCountDistributionView = &view.View{
		Name:        RowsCountDistribution.Name(),
		Description: RowsCountDistribution.Description(),
		Measure:     RowsCountDistribution,
		Aggregation: DefaultLatencyDistribution,
	}
)

var CQLViews = []*view.View{
	RequestCountView,
	QueryLatencyView,
	ExecLatencyView,
	RowsCountDistributionView,
}
