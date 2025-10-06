package request

import (
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	emddlwr "github.com/labstack/echo/v4/middleware"

	common_http "urus.city/common/go/instrumentation/http/common"
	"urus.city/common/go/instrumentation/http/echo/middleware/request/observer"
	"urus.city/common/go/instrumentation/http/echo/middleware/request/observer/prometheus"
)

type (
	// MetricsConfig defines the config for Secure middleware.
	MetricsConfig struct {
		// Skipper defines a function to skip middleware.
		Skipper emddlwr.Skipper

		Observer observer.Observer
	}
)

var (
	// DefaultConfig is the default Secure middleware config.
	DefaultConfig = MetricsConfig{
		Skipper:  emddlwr.DefaultSkipper,
		Observer: &prometheus.Prometheus{},
	}
)

// Metrics middleware
func Metrics() echo.MiddlewareFunc {
	return MetricsWithConfig(DefaultConfig)
}

// MetricsWithConfig metrics middleware with configuration
func MetricsWithConfig(config MetricsConfig) echo.MiddlewareFunc {
	if config.Skipper == nil {
		config.Skipper = DefaultConfig.Skipper
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) (err error) {
			if config.Skipper(c) {
				return next(c)
			}

			start := time.Now()

			req := c.Request()
			res := c.Response()

			if err = next(c); err != nil {
				c.Error(err)
			}

			host := strings.ToLower(req.Host)
			status := res.Status

			defer func() {
				config.Observer.ObserveHTTPRequestsTotal(req.Method, host, status)
				config.Observer.ObserveRequestDurationSeconds(req.Method, host, status, start)
			}()

			config.Observer.ObserveRequestSizeBytes(req.Method, host, status, common_http.CalculateRequestSize(req))
			config.Observer.ObserveResponseSizeBytes(req.Method, host, status, int(res.Size))

			return
		}
	}
}
