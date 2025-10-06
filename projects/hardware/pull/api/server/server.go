package server

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	log "github.com/sirupsen/logrus"
)

// Server is the Controller Pull API Server.
// It contains handlers, middlewares, etc. necessasary to serve pull data
// requests.
//
// Currently it has the only route:
//
//	/readings?sink=SINK_NAME&channel=CHANNEL_NAME&from=FROM_TS&to=TO_TS
//
// (see `RangeScalarReadingsHandler`).
type Server struct {
	e      *echo.Echo
	cfg    Config
	logger log.FieldLogger
}

// New – give it a config, get a server in return.
func New(config Config) (*Server, error) {
	if err := config.Validate(); err != nil {
		return nil, errors.Wrap(err, "invalid server config")
	}

	srv := &Server{
		cfg: config,
		e:   echo.New(),
		logger: log.WithFields(log.Fields{
			"sys": "pull-api-server",
		}),
	}

	srv.setupMiddlewares()
	srv.mountHandlers()

	return srv, nil
}

func (srv *Server) mountHandlers() {
	// all handlers are behind a static token auth middleware
	srv.e.
		Group("", bearerStaticTokenAuth(srv.cfg.Token)).
		GET("/readings", srv.RangeScalarReadingsHandler)
}

func (srv *Server) setupMiddlewares() {
	srv.e.Use(middleware.Recover())

	// set up custom looging with our logrus logger
	srv.e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod:        true,
		LogURI:           true,
		LogStatus:        true,
		LogLatency:       true,
		LogRemoteIP:      true,
		LogContentLength: true,
		LogResponseSize:  true,
		LogError:         true,
		LogValuesFunc: func(c echo.Context, values middleware.RequestLoggerValues) error {
			srv.logger.WithFields(log.Fields{
				"method":        values.Method,
				"uri":           values.URI,
				"status":        values.Status,
				"latency_human": values.Latency,
				"remote_ip":     values.RemoteIP,
				"bytes_in":      values.ContentLength,
				"bytes_out":     values.ResponseSize,
				"error": lo.TernaryF(
					values.Error == nil,
					func() string { return "" },
					func() string { return values.Error.Error() },
				),
			}).Info("request")

			return nil
		},
	}))
}

func (srv *Server) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	srv.e.Server.Handler.ServeHTTP(rw, r)
}
