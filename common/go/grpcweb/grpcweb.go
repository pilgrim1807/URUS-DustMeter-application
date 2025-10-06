package grpcweb

import (
	"net/http"
	"strings"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/improbable-eng/grpc-web/go/grpcweb"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"google.golang.org/grpc"

	"urus.city/common/go/http/middlewares/logging"
)

// OriginIndex ...
type OriginIndex map[string]struct{}

// Config ...
type Config struct {
	ListenAddr   string   `envconfig:"LISTEN_ADDR" required:"true" json:"LISTEN_ADDR"`
	AllowOrigin  []string `envconfig:"CORS_ALLOW_ORIGIN" required:"true" json:"CORS_ALLOW_ORIGIN"`
	AllowMethods []string `envconfig:"CORS_ALLOW_METHODS" required:"true" json:"CORS_ALLOW_METHODS"`
	AllowHeaders []string `envconfig:"CORS_ALLOW_HEADERS" required:"true" json:"CORS_ALLOW_HEADERS"`
}

// Validate ...
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.ListenAddr, validation.Required),
		validation.Field(&c.AllowOrigin, validation.Required),
		validation.Field(&c.AllowMethods, validation.Required),
		validation.Field(&c.AllowHeaders, validation.Required),
	)
}

// Wrap ...
func Wrap(gs *grpc.Server, addr string, allowOrigin, allowMethods, allowHeaders []string) *http.Server {
	grpcWebServer := grpcweb.WrapServer(gs)

	return &http.Server{
		Addr: addr,
		Handler: logging.Middleware(
			WrapHandler(grpcWebServer, allowOrigin, allowMethods, allowHeaders),
		),
	}
}

func WrapWithMuxFunc(gs *grpc.Server, addr string, allowOrigin, allowMethods, allowHeaders []string, muxFunc func(grpcWeb http.Handler) http.Handler) *http.Server {
	wrapped := WrapIntoHandlerWithMuxFunc(gs, allowOrigin, allowMethods, allowHeaders, muxFunc)

	return &http.Server{
		Addr:    addr,
		Handler: logging.Middleware(wrapped),
	}
}

func WrapIntoHandlerWithMuxFunc(gs *grpc.Server, allowOrigin, allowMethods, allowHeaders []string, muxFunc func(grpcWeb http.Handler) http.Handler) http.Handler {
	grpcWebServer := grpcweb.WrapServer(gs)
	mux := muxFunc(WrapHandler(grpcWebServer, allowOrigin, allowMethods, allowHeaders))

	return mux
}

func WrapWithConfigAndMuxFunc(gs *grpc.Server, cfg Config, muxFunc func(grpcWeb http.Handler) http.Handler) *http.Server {
	return WrapWithMuxFunc(gs, cfg.ListenAddr, cfg.AllowOrigin, cfg.AllowMethods, cfg.AllowHeaders, muxFunc)
}

// WrapWithConfig ...
func WrapWithConfig(gs *grpc.Server, cfg Config) *http.Server {
	return Wrap(gs, cfg.ListenAddr, cfg.AllowOrigin, cfg.AllowMethods, cfg.AllowHeaders)
}

// WrapHandler ...
func WrapHandler(grpcWebServer *grpcweb.WrappedGrpcServer, allowOrigin, allowMethods, allowHeaders []string) http.Handler {
	originIndex := makeOriginIndex(allowOrigin)

	return h2c.NewHandler(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				if r.ProtoMajor == 2 {
					grpcWebServer.ServeHTTP(w, r)
				} else {
					w.Header().Set("Access-Control-Allow-Origin", getOriginValue(originIndex, r.Header.Get("Origin")))
					w.Header().Set("Access-Control-Allow-Methods", strings.Join(allowMethods, ", "))
					w.Header().Set("Access-Control-Allow-Headers", strings.Join(allowHeaders, ", "))
					w.Header().Set("grpc-status", "0")
					w.Header().Set("grpc-message", "")

					if grpcWebServer.IsGrpcWebRequest(r) {
						grpcWebServer.ServeHTTP(w, r)
					}
				}
			},
		),
		&http2.Server{},
	)
}

func makeOriginIndex(allowOrigin []string) OriginIndex {
	allowOriginIndex := make(map[string]struct{})

	for _, origin := range allowOrigin {
		allowOriginIndex[origin] = struct{}{}
	}

	return allowOriginIndex
}

func getOriginValue(index OriginIndex, host string) string {
	if _, wildcardOk := index["*"]; wildcardOk {
		return host
	}

	if _, specificOk := index[host]; specificOk {
		return host
	}

	return ""
}
