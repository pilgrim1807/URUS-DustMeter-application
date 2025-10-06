package http

import (
	nhttp "net/http"

	"github.com/labstack/echo/v4"

	"urus.city/common/go/errs"
)

// ErrorMapper maps common errors to error codes appropriate response bodies
func ErrorMapper() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := next(c)

			if err == nil {
				return nil
			}

			if errs.IsValidationErrors(err) {
				return c.JSON(
					nhttp.StatusBadRequest,
					echo.Map{"validation_errors": err},
				)
			}

			if errs.IsNotFoundError(err) {
				return c.JSON(
					nhttp.StatusNotFound,
					echo.Map{"message": "not found: " + err.Error()},
				)
			}

			if errs.IsUnauthorizedError(err) {
				c.Logger().Warnf("unauthorized: %v", err)

				return c.JSON(
					nhttp.StatusUnauthorized,
					echo.Map{"message": "unauthorized"},
				)
			}

			return err
		}
	}
}
