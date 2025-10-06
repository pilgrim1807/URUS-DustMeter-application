package server

import (
	"fmt"
	"strings"

	"github.com/labstack/echo/v4"
)

// bearerStaticTokenAuth returns a middleware which ensures that:
//   - Authorization header is present
//   - Authorization header value is of the shape `Bearer TOKEN`
//   - TOKEN == allowedToken
//
// If any of the conditions are not met, it responds with Unauthorized (401).
func bearerStaticTokenAuth(allowedToken string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			authHeaderParts := strings.Split(authHeader, "Bearer ")
			if len(authHeaderParts) != 2 {
				return echo.ErrUnauthorized.
					SetInternal(fmt.Errorf("len(authHeaderParts) = %v != 2", len(authHeaderParts)))
			}
			token := authHeaderParts[1]
			if token == "" {
				return echo.ErrUnauthorized.
					SetInternal(fmt.Errorf("empty token"))
			}

			if token != allowedToken {
				return echo.ErrUnauthorized.
					SetInternal(fmt.Errorf("invalid token"))
			}

			return next(c)
		}
	}
}
