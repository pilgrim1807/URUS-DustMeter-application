package requestid_ctx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/suite"
)

type RequestIDCtxTestSuite struct {
	suite.Suite
}

func (s *RequestIDCtxTestSuite) TestRequestID() {
	handler := func(c echo.Context) error {
		id := GetRequestIDFromEchoCtx(c)

		return c.JSON(http.StatusTeapot, handlerResponse{RequestID: id})
	}

	e := echo.New()
	e.Use(RequestIDCtxWithConfig(DefaultRequestIDCtxConfig))
	e.GET("/blah", handler)
	srv := httptest.NewServer(e)
	defer srv.Close()

	s.testHandlerResponse(srv.URL, "blah", "blah")
}

func (s *RequestIDCtxTestSuite) TestRequestIDWrongType() {
	handler := func(c echo.Context) error {
		id := GetRequestIDFromEchoCtx(c)

		return c.JSON(http.StatusTeapot, handlerResponse{RequestID: id})
	}

	m := func() echo.MiddlewareFunc {
		return func(next echo.HandlerFunc) echo.HandlerFunc {
			return func(c echo.Context) error {
				type t struct {
					blah string
				}
				c.Set(RequestIDKey, &t{blah: "blah"})

				return next(c)
			}
		}
	}

	e := echo.New()
	e.Use(m())
	e.GET("/blah", handler)
	srv := httptest.NewServer(e)
	defer srv.Close()

	s.testHandlerResponse(srv.URL, "blah", "")
}

func (s *RequestIDCtxTestSuite) TestRequestIDEmpty() {
	handler := func(c echo.Context) error {
		id := GetRequestIDFromEchoCtx(c)

		return c.JSON(http.StatusTeapot, handlerResponse{RequestID: id})
	}

	e := echo.New()
	e.Use(RequestIDCtxWithConfig(DefaultRequestIDCtxConfig))
	e.GET("/blah", handler)
	srv := httptest.NewServer(e)
	defer srv.Close()

	s.testHandlerResponse(srv.URL, "", "")
}

func (s *RequestIDCtxTestSuite) TestNativeContextFunctions() {
	handler := func(c echo.Context) error {
		ctx := GetContextWithValue(c)

		return c.JSON(http.StatusTeapot, handlerResponse{RequestID: GetRequestID(ctx)})
	}

	e := echo.New()
	e.Use(RequestIDCtxWithConfig(DefaultRequestIDCtxConfig))
	e.GET("/blah", handler)
	srv := httptest.NewServer(e)
	defer srv.Close()

	s.testHandlerResponse(srv.URL, "blah", "blah")
}

func TestRequestIDCtxTestSuite(t *testing.T) {
	suite.Run(t, &RequestIDCtxTestSuite{})
}

type handlerResponse struct {
	RequestID string `json:"request_id"`
}

func (s *RequestIDCtxTestSuite) testHandlerResponse(url string, setID, expectedID string) {
	req, err := http.NewRequest("GET", url+"/blah", nil)
	s.Require().NoError(err)

	if setID != "" {
		req.Header.Set(echo.HeaderXRequestID, setID)
	}

	c := http.Client{}
	resp, err := c.Do(req)
	s.Require().NoError(err)

	var t handlerResponse
	err = json.NewDecoder(resp.Body).Decode(&t)
	s.Require().NoError(err)

	s.Require().Equal(expectedID, t.RequestID)
}
