package prometheus

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// Prometheus Observer
type Prometheus struct{}

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "A counter for requests to the wrapped handler.",
		},
		[]string{"host", "code", "method"},
	)

	requestDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "A histogram of request latencies.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"host", "code", "method"},
	)

	requestSizeBytes = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_size_bytes",
			Help:    "A histogram of request sizes.",
			Buckets: []float64{50, 200, 500, 900, 1500},
		},
		[]string{"host", "code", "method"},
	)

	responseSizeBytes = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_response_size_bytes",
			Help:    "A histogram of response sizes.",
			Buckets: []float64{50, 200, 500, 900, 1500},
		},
		[]string{"host", "code", "method"},
	)
)

func init() {
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(requestDurationSeconds)
	prometheus.MustRegister(requestSizeBytes)
	prometheus.MustRegister(responseSizeBytes)
}

// ObserveHTTPRequestsTotal ...
func (p *Prometheus) ObserveHTTPRequestsTotal(method, host string, status int) {
	httpRequestsTotal.WithLabelValues(
		host, strconv.Itoa(status), method,
	).Inc()
}

// ObserveRequestDurationSeconds ...
func (p *Prometheus) ObserveRequestDurationSeconds(method, host string, status int, start time.Time) {
	requestDurationSeconds.WithLabelValues(
		host, strconv.Itoa(status), method,
	).Observe(time.Since(start).Seconds())
}

// ObserveRequestSizeBytes ...
func (p *Prometheus) ObserveRequestSizeBytes(method, host string, status int, size int) {
	requestSizeBytes.WithLabelValues(
		host, strconv.Itoa(status), method,
	).Observe(float64(size))
}

// ObserveResponseSizeBytes ...
func (p *Prometheus) ObserveResponseSizeBytes(method, host string, status int, size int) {
	responseSizeBytes.WithLabelValues(
		host, strconv.Itoa(status), method,
	).Observe(float64(size))
}
