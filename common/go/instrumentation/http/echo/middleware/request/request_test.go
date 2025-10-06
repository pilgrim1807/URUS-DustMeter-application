package request

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	emddlwr "github.com/labstack/echo/v4/middleware"
	tmock "github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"urus.city/common/go/instrumentation/http/echo/middleware/request/observer/mock"
)

type MiddlewareTestSuite struct {
	suite.Suite
}

func (s *MiddlewareTestSuite) TestAll() {
	type testCase struct {
		method    string
		path      string
		expStatus int
	}

	tcs := []testCase{
		{
			method:    "GET",
			path:      "/get-200-ok",
			expStatus: 200,
		},
		{
			method:    "POST",
			path:      "/post-201-created",
			expStatus: 201,
		},
		{
			method:    "PUT",
			path:      "/not-existent-one",
			expStatus: 404,
		},
		{
			method:    "GET",
			path:      "/post-201-created",
			expStatus: 405,
		},
	}

	for _, tc := range tcs {
		func() {
			mock, srv := s.setupMocks()
			defer func() {
				srv.Close()
				s.Require().True(mock.AssertExpectations(s.T()))
			}()

			host := strings.TrimPrefix(srv.URL, "http://")
			mock.On(
				"ObserveHTTPRequestsTotal", tc.method, host, tc.expStatus,
			).Once()
			mock.On(
				"ObserveRequestDurationSeconds", tc.method, host, tc.expStatus, tmock.MatchedBy(func(t time.Time) bool {
					return t.After(time.Now().Add(-1*time.Minute)) && t.Before(time.Now())
				}),
			).Once()
			mock.On(
				"ObserveRequestSizeBytes", tc.method, host, tc.expStatus, tmock.MatchedBy(func(n int) bool {
					return n > 0
				}),
			).Once()
			mock.On(
				"ObserveResponseSizeBytes", tc.method, host, tc.expStatus, tmock.MatchedBy(func(n int) bool {
					return n > 0
				}),
			).Once()

			req, err := http.NewRequest(tc.method, srv.URL+tc.path, nil)
			s.Require().NoError(err)

			c := &http.Client{}
			resp, err := c.Do(req)
			s.Require().NoError(err)

			s.Require().Equal(tc.expStatus, resp.StatusCode)
		}()
	}
}

func (s *MiddlewareTestSuite) setupMocks() (*mock.Mock, *httptest.Server) {
	mock := &mock.Mock{}
	e := echo.New()

	e.Use(MetricsWithConfig(MetricsConfig{
		Skipper:  emddlwr.DefaultSkipper,
		Observer: mock,
	}))

	e.GET("/get-200-ok", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	e.POST("/post-201-created", func(c echo.Context) error {
		return c.JSON(http.StatusCreated, map[string]string{"status": "created"})
	})

	srv := httptest.NewServer(e)

	return mock, srv
}

func TestMiddlewareTestSuite(t *testing.T) {
	suite.Run(t, &MiddlewareTestSuite{})
}
