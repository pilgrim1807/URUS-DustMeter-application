package debugsrv

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/pprof"
	"runtime"
	"strings"
	"sync"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// New creates new DebugSrv instance
func New(appName, appVersion, httpAddr string) *DebugSrv {
	s := &DebugSrv{
		AppName:    appName,
		AppVersion: appVersion,
		httpAddr:   httpAddr,
	}

	s.PrintDebugInformation()

	s.populateRoutes()

	return s
}

// DebugSrv is a debug server
type DebugSrv struct {
	AppName            string
	AppVersion         string
	httpAddr           string
	httpSrv            *http.Server
	mux                *http.ServeMux
	livenessCheckFunc  func() bool
	readinessCheckFunc func() bool
	mutex              sync.Mutex
}

// SetLivenessCheck defines liveness check handler
func (s *DebugSrv) SetLivenessCheck(f func() bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.livenessCheckFunc = f
}

// SetReadinessCheck defines readiness check handler
func (s *DebugSrv) SetReadinessCheck(f func() bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.readinessCheckFunc = f
}

func (s *DebugSrv) getCheckFunc(name string) (func() bool, error) {
	switch name {
	case "liveness":
		return s.livenessCheckFunc, nil
	case "readiness":
		return s.readinessCheckFunc, nil
	}
	return nil, errors.New("unknown function requested")
}

func (s *DebugSrv) checkHandler(w http.ResponseWriter, r *http.Request) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	f, err := s.getCheckFunc(strings.TrimPrefix(r.RequestURI, "/checks/"))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}

	if f == nil {
		http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
		return
	}

	if f() {
		http.Error(w, http.StatusText(http.StatusOK), http.StatusOK)
		return
	}

	http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
}

func (s *DebugSrv) application(w http.ResponseWriter, r *http.Request) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	http.Error(w, fmt.Sprintf("%s=%s", s.AppName, s.AppVersion), http.StatusOK)
}

func (s *DebugSrv) getIndexContents() []byte {
	return []byte(fmt.Sprintf(`<html>
	<head>
		<title>Debug Server</title>
	</head>
	<body>
		<h3>Welcome to Debug Server</h3>
		<div>
			Application: %s@%s
		</div>
		<div>
			<ul>
				<li><a href="/debug/pprof/">Pprof handlers</a></li>
				<li><a href="/metrics">Prometheus metrics</a></li>
				<li><a href="/application">Application version</a></li>
			</ul>
		</div>
	</body>
	</html>`, s.AppName, s.AppVersion))
}

func (s *DebugSrv) populateRoutes() {
	s.mux = http.NewServeMux()

	// pprof
	s.mux.Handle("/debug/pprof/", http.HandlerFunc(pprof.Index))
	s.mux.Handle("/debug/pprof/cmdline", http.HandlerFunc(pprof.Cmdline))
	s.mux.Handle("/debug/pprof/profile", http.HandlerFunc(pprof.Profile))
	s.mux.Handle("/debug/pprof/symbol", http.HandlerFunc(pprof.Symbol))
	s.mux.Handle("/debug/pprof/trace", http.HandlerFunc(pprof.Trace))

	// checks
	s.mux.HandleFunc("/checks/liveness", s.checkHandler)
	s.mux.HandleFunc("/checks/readiness", s.checkHandler)

	// Prometheus metrics
	s.mux.Handle("/metrics", promhttp.Handler())

	// Version handler
	s.mux.HandleFunc("/application", s.application)

	// Index
	s.mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		// The "/" pattern matches everything, so we need to check
		// that we're at the root here.
		if req.URL.Path != "/" {
			http.NotFound(w, req)
			return
		}
		w.Write(s.getIndexContents())
	})
}

// ServeHTTP implementation for http.Handler
func (s *DebugSrv) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// ListenAndServe runs http server on internal port
func (s *DebugSrv) ListenAndServe() error {
	s.mutex.Lock()
	s.httpSrv = &http.Server{
		Addr:    s.httpAddr,
		Handler: s,
	}
	s.mutex.Unlock()

	return s.httpSrv.ListenAndServe()
}

// Shutdown shuts down the http server
func (s *DebugSrv) Shutdown(ctx context.Context) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.httpSrv != nil {
		s.httpSrv.Shutdown(ctx)
	}
}

// PrintDebugInformation prints debug info about the current binary
func (s *DebugSrv) PrintDebugInformation() {
	log.Printf("[DebugSrv] Starting for %s=%s, address: %s\n", s.AppName, s.AppVersion, s.httpAddr)
	log.Printf("[DebugSrv] Go version the binary built with: %s\n", runtime.Version())
	log.Printf("[DebugSrv] GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))
}
