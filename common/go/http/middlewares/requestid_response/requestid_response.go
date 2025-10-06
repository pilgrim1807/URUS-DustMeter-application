package requestid_response

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	rid "urus.city/common/go/http/middlewares/requestid_ctx"
)

var (
	// DefaultRequestIDResponseConfig ...
	DefaultRequestIDResponseConfig = RequestIDResponseConfig{
		Skipper: middleware.DefaultSkipper,
	}
)

// RequestIDResponseConfig ...
type RequestIDResponseConfig struct {
	Skipper middleware.Skipper
}

// RequestIDResponseWithConfig ...
func RequestIDResponseWithConfig(config RequestIDResponseConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			id := rid.GetRequestIDFromRequest(c)
			if id != "" {
				c.Response().Header().Set(echo.HeaderXRequestID, id)
			}

			return next(c)
		}
	}
}
