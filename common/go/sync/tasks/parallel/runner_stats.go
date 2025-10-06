package parallel

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"urus.city/common/go/sync/tasks"
)

var (
	mxTotalTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "parallel_task_runner_total_tasks",
		Help: "The total number of tasks finished",
	}, []string{"scope"})

	mxCurOutstanding = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "parallel_task_runner_cur_outstanding_tasks",
		Help: "The number of outstanding tasks",
	}, []string{"scope"})

	mxMaxOutstanding = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "parallel_task_runner_max_outstanding_tasks",
		Help: "The maximum seen number of outstanding tasks",
	}, []string{"scope"})

	mxCurParallel = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "parallel_task_runner_cur_parallel_tasks",
		Help: "The number of currently running tasks",
	}, []string{"scope"})

	mxMaxParallel = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "parallel_task_runner_max_parallel_tasks",
		Help: "The maximum seen number of tasks running in parallel",
	}, []string{"scope"})
)

// StatsHooks is used to track useful Runner stats, like the number of currently running tasks, etc
type StatsHooks struct {
	m            *sync.Mutex
	stats        *Stats
	metricsScope string
}

// Stats ...
type Stats struct {
	CurParallel    int
	MaxParallel    int
	CurOutstanding int
	MaxOutstanding int
}

var _ RunnerHooks = (*StatsHooks)(nil)

// NewStatsHooks ...
func NewStatsHooks(metricsScope string) *StatsHooks {
	return &StatsHooks{
		m:            &sync.Mutex{},
		stats:        &Stats{},
		metricsScope: metricsScope,
	}
}

// OnTasksEnqueued ...
func (h *StatsHooks) OnTasksEnqueued(tsks []tasks.Task) {
	h.m.Lock()
	defer h.m.Unlock()

	h.stats.CurOutstanding += len(tsks)

	if h.stats.CurOutstanding > h.stats.MaxOutstanding {
		h.stats.MaxOutstanding = h.stats.CurOutstanding
	}

	mxCurOutstanding.WithLabelValues(h.metricsScope).Set(float64(h.stats.CurOutstanding))
	mxMaxOutstanding.WithLabelValues(h.metricsScope).Set(float64(h.stats.MaxOutstanding))
}

// OnTaskStarted ...
func (h *StatsHooks) OnTaskStarted(t tasks.Task) {
	h.m.Lock()
	defer h.m.Unlock()

	h.stats.CurOutstanding--
	h.stats.CurParallel++

	if h.stats.CurParallel > h.stats.MaxParallel {
		h.stats.MaxParallel = h.stats.CurParallel
	}

	mxCurOutstanding.WithLabelValues(h.metricsScope).Set(float64(h.stats.CurOutstanding))
	mxCurParallel.WithLabelValues(h.metricsScope).Set(float64(h.stats.CurParallel))
	mxMaxParallel.WithLabelValues(h.metricsScope).Set(float64(h.stats.MaxParallel))
}

// OnTaskFinished ...
func (h *StatsHooks) OnTaskFinished(t tasks.Task) {
	h.m.Lock()
	defer h.m.Unlock()

	h.stats.CurParallel--

	mxCurParallel.WithLabelValues(h.metricsScope).Set(float64(h.stats.CurParallel))
	mxTotalTotal.WithLabelValues(h.metricsScope).Add(1)
}

// GetStats returns the current stats
func (h *StatsHooks) GetStats() Stats {
	h.m.Lock()
	defer h.m.Unlock()

	return *h.stats
}
