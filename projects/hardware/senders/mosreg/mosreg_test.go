package mosreg

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	echo "github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"urus.city/projects/hardware/senders"
	"urus.city/projects/hardware/sensors"
)

type M = map[string]interface{}

func (s *rgisSenderTestSuite) TestSend() {
	s.handlerM.On(
		"Handle",
		M{
			"jsonrpc": "2.0",
			"method":  "IOT.DSDATA.INSERTDATA",
			"params": M{
				"id":              "5a4e67e8b917df79d757daad",
				"timestamp":       "2021-09-03T11:13:14.000000015Z",
				"another_test_rd": 123.34,
				"test_rd":         123.34,
			},
			"id": float64(1),
		},
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusAccepted, echo.Map{"status": true, "transferID": 1234})
	}).Once()

	err := s.sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 15, time.UTC), nil, []sensors.Reading{
		{
			Name:  "test_rd",
			Value: 123.34,
		},
		{
			Name:  "another_test_rd",
			Value: 123.34,
		},
	})
	s.Require().NoError(err)
}

func (s *rgisSenderTestSuite) TestSendWithBadHTTPCode() {
	s.handlerM.On(
		"Handle",
		M{
			"jsonrpc": "2.0",
			"method":  "IOT.DSDATA.INSERTDATA",
			"params": M{
				"id":              "5a4e67e8b917df79d757daad",
				"timestamp":       "2021-09-03T11:13:14.000000015Z",
				"another_test_rd": 123.34,
			},
			"id": float64(1),
		},
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusBadGateway, echo.Map{"status": false, "transferID": 1234})
	}).Once()

	err := s.sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 15, time.UTC), nil, []sensors.Reading{
		{
			Name:  "another_test_rd",
			Value: 123.34,
		},
	})
	s.Require().Error(err)
	s.Require().Equal("unexpected status code received: expected 200-202 but got 502", err.Error())
}

func (s *rgisSenderTestSuite) TestSendWithWhitelist() {
	s.handlerM.On(
		"Handle",
		M{
			"jsonrpc": "2.0",
			"method":  "IOT.DSDATA.INSERTDATA",
			"params": M{
				"id":              "5a4e67e8b917df79d757daad",
				"timestamp":       "2021-09-03T11:13:14.000000015Z",
				"another_test_rd": 123.34,
			},
			"id": float64(1),
		},
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusBadGateway, echo.Map{"status": false, "transferID": 1234})
	}).Once()

	err := s.sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 15, time.UTC), nil, []sensors.Reading{
		{
			Name:  "another_test_rd",
			Value: 123.34,
		},
		{
			Name:  "not_in_whitelist",
			Value: 123.34,
		},
	})
	s.Require().Error(err)
	s.Require().Equal("unexpected status code received: expected 200-202 but got 502", err.Error())
}

// =================================
// Definitions
// =================================
type rgisSenderTestSuite struct {
	suite.Suite

	ctx      context.Context
	cancelFn context.CancelFunc

	sender senders.Sender
	srv    *httptest.Server

	handlerM *httpHandlerMock
}

func (s *rgisSenderTestSuite) SetupTest() {
	s.ctx, s.cancelFn = context.WithTimeout(context.Background(), 10*time.Second)
	s.handlerM = &httpHandlerMock{}

	e := echo.New()
	e.Use(middleware.Logger())

	e.POST("/ingest", s.handlerM.Handle)

	s.srv = httptest.NewServer(e)

	var err error
	s.sender, err = New(Config{
		DeviceExtID:     "5a4e67e8b917df79d757daad",
		Endpoint:        s.srv.URL + "/ingest",
		HTTPTimeout:     10 * time.Second,
		Schema:          "v1",
		SensorWhitelist: StringSet{"test_rd": struct{}{}, "another_test_rd": struct{}{}},
	})
	s.Require().NoError(err)
}

func (s *rgisSenderTestSuite) TearDownTest() {
	s.cancelFn()
	s.srv.Close()
}

func TestRgisSenderTestSuite(t *testing.T) {
	suite.Run(t, &rgisSenderTestSuite{})
}

type httpHandlerMock struct {
	mock.Mock
}

func (mo *httpHandlerMock) Handle(c echo.Context) error {
	pm := make(map[string]interface{})
	if err := json.NewDecoder(c.Request().Body).Decode(&pm); err != nil {
		return err
	}

	args := mo.Called(pm)
	return args.Get(0).(func(echo.Context) error)(c)
}
