package echo_server

import (
	echo "github.com/labstack/echo/v4"
)

// EchoServer is an interface used by Handlers::Register() to automatically map handlers to routes
type EchoServer interface {
	// Any registers a new route for all HTTP methods and path with matching handler
	// in the router with optional route-level middleware.
	Any(path string, handler echo.HandlerFunc, middleware ...echo.MiddlewareFunc) []*echo.Route
	// CONNECT registers a new CONNECT route for a path with matching handler in the
	// router with optional route-level middleware.
	CONNECT(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) *echo.Route
	// DELETE implements `Echo#DELETE()`
	DELETE(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) *echo.Route
	// GET implements `Echo#GET()`
	GET(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) *echo.Route
	// HEAD implements `Echo#HEAD()`
	HEAD(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) *echo.Route
	// OPTIONS implements `Echo#OPTIONS()`
	OPTIONS(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) *echo.Route
	// PATCH implements `Echo#PATCH()`
	PATCH(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) *echo.Route
	// POST implements `Echo#POST()`
	POST(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) *echo.Route
	// PUT implements `Echo#PUT()`
	PUT(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) *echo.Route
	// TRACE implements `Echo#TRACE()`
	TRACE(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) *echo.Route
}
