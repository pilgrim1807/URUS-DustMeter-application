package http

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"urus.city/common/go/errs"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

func TestValidationErrorsMapping(t *testing.T) {
	r := require.New(t)

	mw := ErrorMapper()

	h := mw(func(c echo.Context) error {
		return validation.Errors{
			"name": validation.NewError("code", "must not be empty"),
		}
	})

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h(c)

	r.NoError(err)
	r.Equal(400, rec.Code)
	r.JSONEq(
		`{
			"validation_errors": {
				"name": "must not be empty"
			}
		}`,
		rec.Body.String(),
	)
}

func TestNotFoundErrorsMapping(t *testing.T) {
	r := require.New(t)

	mw := ErrorMapper()

	h := mw(func(c echo.Context) error {
		return errs.NewNotFoundError(fmt.Errorf("not here"))
	})

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h(c)

	r.NoError(err)
	r.Equal(404, rec.Code)
	r.JSONEq(
		`{
			"message": "not found: not here"
		}`,
		rec.Body.String(),
	)
}

func TestUnauthorizedMapping(t *testing.T) {
	r := require.New(t)

	mw := ErrorMapper()

	h := mw(func(c echo.Context) error {
		return errs.NewUnauthorizedError(fmt.Errorf("not allowed"))
	})

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h(c)

	r.NoError(err)
	r.Equal(401, rec.Code)
	r.JSONEq(
		`{
			"message": "unauthorized"
		}`,
		rec.Body.String(),
	)
}

func TestErrorMapperOtherErrors(t *testing.T) {
	r := require.New(t)

	mw := ErrorMapper()

	otherErr := fmt.Errorf("other error")
	h := mw(func(c echo.Context) error {
		return otherErr
	})

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h(c)

	r.Error(err)
	r.Equal(otherErr, err)
}

func TestErrorMapperNoError(t *testing.T) {
	r := require.New(t)

	mw := ErrorMapper()

	h := mw(func(c echo.Context) error {
		return c.JSON(
			http.StatusOK,
			echo.Map{"json": "of a ..."},
		)
	})

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h(c)

	r.NoError(err)
	r.Equal(200, rec.Code)
	r.JSONEq(
		`{
			"json": "of a ..."
		}`,
		rec.Body.String(),
	)
}
