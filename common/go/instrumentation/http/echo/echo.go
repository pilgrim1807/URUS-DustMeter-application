package echo

import (
	"github.com/labstack/echo/v4"
	"go.opencensus.io/plugin/ochttp"
)

// InstrumentEchoServer adds OpenCensus tracing to echo server
func InstrumentEchoServer(e *echo.Echo) {
	ocHandler := &ochttp.Handler{Handler: e, IsPublicEndpoint: true}
	e.Server.Handler = ocHandler
}
