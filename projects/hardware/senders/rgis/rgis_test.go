package rgis

import (
	"context"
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

type rgisSenderTestSuite struct {
	suite.Suite

	ctx      context.Context
	cancelFn context.CancelFunc

	sender senders.Sender
	srv    *httptest.Server

	handlerM *httpHandlerMock
}

func (s *rgisSenderTestSuite) TestSend() {
	s.handlerM.On(
		"Handle",
		`{"time":1630667594,"post_id":"test-post","data":[{"name":"Тестовое вещество","formula":"hz","pdk":1.2,"val":123.34,"unit":"мг/м³"}]}`,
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

func (s *rgisSenderTestSuite) TestSendWithPayloadStatusFalse() {
	s.handlerM.On(
		"Handle",
		`{"time":1630667594,"post_id":"test-post","data":[{"name":"Тестовое вещество","formula":"hz","pdk":1.2,"val":123.34,"unit":"мг/м³"}]}`,
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusAccepted, echo.Map{"status": false, "transferID": 1234})
	}).Once()

	err := s.sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 15, time.UTC), nil, []sensors.Reading{
		{
			Name:  "another_test_rd",
			Value: 123.34,
		},
	})
	s.Require().Error(err)
	s.Require().Equal("unexpected rgis response status from payload: status=`false` transfer_id=`1234`", err.Error())
}

func (s *rgisSenderTestSuite) TestSendWithBadHTTPCode() {
	s.handlerM.On(
		"Handle",
		`{"time":1630667594,"post_id":"test-post","data":[{"name":"Тестовое вещество","formula":"hz","pdk":1.2,"val":123.34,"unit":"мг/м³"}]}`,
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

func (s *rgisSenderTestSuite) SetupTest() {
	s.ctx, s.cancelFn = context.WithTimeout(context.Background(), 10*time.Second)
	s.handlerM = &httpHandlerMock{}

	e := echo.New()
	e.Use(middleware.Logger())

	e.GET("/rgis", s.handlerM.Handle)

	s.srv = httptest.NewServer(e)

	var err error
	s.sender, err = New(Config{
		Endpoint:    s.srv.URL + "/rgis",
		HTTPTimeout: 10 * time.Second,
		PostID:      "test-post",
		Sensors: map[string]SensorInfo{
			"another_test_rd": SensorInfo{
				AgentName: "Тестовое вещество",
				Formula:   "hz",
				PDK:       1.2,
				UnitName:  "мг/м³",
			},
		},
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

func (m *httpHandlerMock) Handle(c echo.Context) error {
	payload := c.QueryParams().Get("monitoring")

	args := m.Called(payload)
	return args.Get(0).(func(echo.Context) error)(c)
}
