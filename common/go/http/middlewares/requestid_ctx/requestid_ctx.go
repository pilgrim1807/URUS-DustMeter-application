package requestid_ctx

import (
	"context"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// RequestIDKey in echo's context
const RequestIDKey = "RequestID"

// RequestIDKeyInContext defines name for request ID parameter key in native context
const RequestIDKeyInContext RequestIDKeyType = RequestIDKey

var (
	// DefaultRequestIDCtxConfig ...
	DefaultRequestIDCtxConfig = RequestIDCtxConfig{
		Skipper: middleware.DefaultSkipper,
	}
)

// RequestIDKeyType is set to follow documentation for WithValue usage
type RequestIDKeyType string

// RequestIDCtxConfig ...
type RequestIDCtxConfig struct {
	Skipper middleware.Skipper
}

// RequestIDCtxWithConfig middleware sets Request ID value to echo's context
func RequestIDCtxWithConfig(config RequestIDCtxConfig) echo.MiddlewareFunc {
	if config.Skipper == nil {
		config.Skipper = DefaultRequestIDCtxConfig.Skipper
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			id := GetRequestIDFromRequest(c)
			if id != "" {
				c.Set(RequestIDKey, id)
			}

			return next(c)
		}
	}
}

// GetRequestIDFromRequest ...
func GetRequestIDFromRequest(c echo.Context) string {
	return c.Request().Header.Get(echo.HeaderXRequestID)
}

// GetRequestIDFromEchoCtx ...
func GetRequestIDFromEchoCtx(c echo.Context) (id string) {
	id, _ = c.Get(RequestIDKey).(string)
	return
}

// GetContextWithValue ...
func GetContextWithValue(c echo.Context) context.Context {
	return context.WithValue(c.Request().Context(), RequestIDKeyInContext, GetRequestIDFromEchoCtx(c))
}

// GetRequestID ...
func GetRequestID(ctx context.Context) (v string) {
	v, _ = ctx.Value(RequestIDKeyInContext).(string)
	return v
}
