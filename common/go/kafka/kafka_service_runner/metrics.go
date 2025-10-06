package kafka_service_runner

import (
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
)

type metrics struct {
	progress        *prometheus.CounterVec
	fatalErrors     *prometheus.CounterVec
	actualBatchSize *prometheus.GaugeVec
	skippedMessages prometheus.Counter
}

func newMectrics() *metrics {
	m := &metrics{}

	ksrServiceName := "ksr"

	m.progress = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: ksrServiceName,
			Subsystem: "",
			Name:      "progress_total",
			Help:      "The progress of message processing classified by error kind and code.",
		},
		[]string{"type", "error_code"},
	)

	m.fatalErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: ksrServiceName,
			Subsystem: "",
			Name:      "fatal_errors_total",
			Help:      "The count of fatal errors.",
		},
		[]string{},
	)

	m.actualBatchSize = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: ksrServiceName,
			Subsystem: "",
			Name:      "actual_batch_size",
			Help:      "The actual size of message batches.",
		},
		[]string{},
	)

	m.skippedMessages = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: ksrServiceName,
		Subsystem: "",
		Name:      "skipped_messages",
		Help:      "The count of skipped messages.",
	})

	prometheus.MustRegister(m.progress)
	prometheus.MustRegister(m.fatalErrors)
	prometheus.MustRegister(m.actualBatchSize)
	prometheus.MustRegister(m.skippedMessages)

	return m
}

func (mx *metrics) unregister() {
	prometheus.Unregister(mx.actualBatchSize)
	prometheus.Unregister(mx.fatalErrors)
	prometheus.Unregister(mx.progress)
	prometheus.Unregister(mx.skippedMessages)
}

func (mx *metrics) observeBatchMessageResult(bm *batchMessage) {
	switch bm.mark {
	case BatchResultSuccess:
		mx.observeMessageSuccess()

	case BatchResultRetry:
		mx.observeMessageRerouted("retry", bm.err)

	case BatchResultDLQ:
		mx.observeMessageRerouted("dlq", bm.err)

	case BatchResultSkip:
		mx.observeMessageSkipped()

	default:
		mx.observeFatalError(bm.err)
	}
}

func (mx *metrics) observeMessageRerouted(dst string, procErr error) {
	errorCode := "unknown"
	if rerr, ok := procErr.(Error); ok {
		errorCode = strconv.Itoa(rerr.Code())
	}

	mx.progress.With(prometheus.Labels{
		"type":       dst,
		"error_code": errorCode,
	}).Inc()
}

func (mx *metrics) observeMessageSuccess() {
	mx.progress.With(prometheus.Labels{
		"type":       "success",
		"error_code": "",
	}).Inc()
}

func (mx *metrics) observeMessageSkipped() {
	mx.skippedMessages.Inc()
}

func (mx *metrics) observeFatalError(err error) {
	mx.fatalErrors.With(prometheus.Labels{}).Inc()
}

func (mx *metrics) observeBatchSize(sz int) {
	mx.actualBatchSize.With(prometheus.Labels{}).Set(float64(sz))
}
