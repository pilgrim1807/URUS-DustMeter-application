package middleware

import (
	"github.com/labstack/echo/v4"
)

// EchoWithMiddleware implements wrapper on labstack's Echo
// to preserve clean syntax on using custom middlewares for amount
// of routes
type EchoWithMiddleware struct {
	e      *echo.Echo
	mdlwrs []echo.MiddlewareFunc
}

// WithMiddleware allows to wrap a set of routes with set of middlewares
func WithMiddleware(e *echo.Echo, fn func(e *EchoWithMiddleware), mdlwrs ...echo.MiddlewareFunc) {
	ewm := &EchoWithMiddleware{
		e:      e,
		mdlwrs: mdlwrs,
	}

	fn(ewm)
}

// CONNECT registers a new CONNECT route for a path with matching handler in the
// router with optional route-level middleware.
func (e *EchoWithMiddleware) CONNECT(path string, h echo.HandlerFunc) *echo.Route {
	return e.e.CONNECT(path, h, e.mdlwrs...)
}

// DELETE registers a new DELETE route for a path with matching handler in the router
// with optional route-level middleware.
func (e *EchoWithMiddleware) DELETE(path string, h echo.HandlerFunc) *echo.Route {
	return e.e.DELETE(path, h, e.mdlwrs...)
}

// GET registers a new GET route for a path with matching handler in the router
// with optional route-level middleware.
func (e *EchoWithMiddleware) GET(path string, h echo.HandlerFunc) *echo.Route {
	return e.e.GET(path, h, e.mdlwrs...)
}

// HEAD registers a new HEAD route for a path with matching handler in the
// router with optional route-level middleware.
func (e *EchoWithMiddleware) HEAD(path string, h echo.HandlerFunc) *echo.Route {
	return e.e.HEAD(path, h, e.mdlwrs...)
}

// OPTIONS registers a new OPTIONS route for a path with matching handler in the
// router with optional route-level middleware.
func (e *EchoWithMiddleware) OPTIONS(path string, h echo.HandlerFunc) *echo.Route {
	return e.e.OPTIONS(path, h, e.mdlwrs...)
}

// PATCH registers a new PATCH route for a path with matching handler in the
// router with optional route-level middleware.
func (e *EchoWithMiddleware) PATCH(path string, h echo.HandlerFunc) *echo.Route {
	return e.e.PATCH(path, h, e.mdlwrs...)
}

// POST registers a new POST route for a path with matching handler in the
// router with optional route-level middleware.
func (e *EchoWithMiddleware) POST(path string, h echo.HandlerFunc) *echo.Route {
	return e.e.POST(path, h, e.mdlwrs...)
}

// PUT registers a new PUT route for a path with matching handler in the
// router with optional route-level middleware.
func (e *EchoWithMiddleware) PUT(path string, h echo.HandlerFunc) *echo.Route {
	return e.e.PUT(path, h, e.mdlwrs...)
}

// TRACE registers a new TRACE route for a path with matching handler in the
// router with optional route-level middleware.
func (e *EchoWithMiddleware) TRACE(path string, h echo.HandlerFunc) *echo.Route {
	return e.e.TRACE(path, h, e.mdlwrs...)
}
