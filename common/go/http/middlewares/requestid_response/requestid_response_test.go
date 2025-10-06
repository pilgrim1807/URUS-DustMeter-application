package requestid_response

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/suite"
)

type RequestIDResponseTestSuite struct {
	suite.Suite
}

func (s *RequestIDResponseTestSuite) TestRequestID() {
	handler := func(c echo.Context) error {
		return c.NoContent(http.StatusTeapot)
	}

	e := echo.New()
	e.Use(RequestIDResponseWithConfig(DefaultRequestIDResponseConfig))
	e.GET("/blah", handler)
	srv := httptest.NewServer(e)
	defer srv.Close()

	req, err := http.NewRequest("GET", srv.URL+"/blah", nil)
	s.Require().NoError(err)

	req.Header.Set(echo.HeaderXRequestID, "blah")

	c := http.Client{}
	resp, err := c.Do(req)
	s.Require().NoError(err)

	s.Require().Equal(http.StatusTeapot, resp.StatusCode)
	s.Require().Equal("blah", resp.Header.Get(echo.HeaderXRequestID))
}

func (s *RequestIDResponseTestSuite) TestRequestIDEmpty() {
	handler := func(c echo.Context) error {
		return c.NoContent(http.StatusTeapot)
	}

	e := echo.New()
	e.Use(RequestIDResponseWithConfig(DefaultRequestIDResponseConfig))
	e.GET("/blah", handler)
	srv := httptest.NewServer(e)
	defer srv.Close()

	req, err := http.NewRequest("GET", srv.URL+"/blah", nil)
	s.Require().NoError(err)

	c := http.Client{}
	resp, err := c.Do(req)
	s.Require().NoError(err)

	s.Require().Equal(http.StatusTeapot, resp.StatusCode)
	s.Require().Empty(resp.Header.Get(echo.HeaderXRequestID))
}

func TestRequestIDResponseTestSuite(t *testing.T) {
	suite.Run(t, &RequestIDResponseTestSuite{})
}
