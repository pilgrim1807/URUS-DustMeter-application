package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/sirupsen/logrus"

	echo "github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/sensors"
)

func init() {
	logrus.SetLevel(logrus.TraceLevel)
}

type M = map[string]interface{}

func (s *httpSenderTestSuite) TestSend() {
	sender, err := New(Config{
		DeviceExtID:      "5a4e67e8b917df79d757daad",
		Endpoint:         s.srv.URL + "/ingest",
		HTTPTimeout:      10 * time.Second,
		Method:           "POST",
		GetParameterName: "input",
		Schema:           "mosreg_v1_json",
		SensorWhitelist:  StringSet{"test_rd": struct{}{}, "another_test_rd": struct{}{}},
	})
	s.Require().NoError(err)

	s.handlerM.On(
		"HandlePOST",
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

	err = sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 15, time.UTC), nil, []sensors.Reading{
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

func (s *httpSenderTestSuite) TestSendWithBadHTTPCode() {
	sender, err := New(Config{
		DeviceExtID:      "5a4e67e8b917df79d757daad",
		Endpoint:         s.srv.URL + "/ingest",
		HTTPTimeout:      10 * time.Second,
		Method:           "POST",
		GetParameterName: "input",
		Schema:           "mosreg_v1_json",
		SensorWhitelist:  StringSet{"test_rd": struct{}{}, "another_test_rd": struct{}{}},
	})
	s.Require().NoError(err)

	s.handlerM.On(
		"HandlePOST",
		M{
			"jsonrpc": "2.0",
			"method":  "IOT.DSDATA.INSERTDATA",
			"params": M{
				"id":              "5a4e67e8b917df79d757daad",
				"timestamp":       "2021-09-03T11:13:14Z",
				"another_test_rd": 123.34,
			},
			"id": float64(1),
		},
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusBadGateway, echo.Map{"status": false, "transferID": 1234})
	}).Once()

	err = sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 0, time.UTC), nil, []sensors.Reading{
		{
			Name:  "another_test_rd",
			Value: 123.34,
		},
	})
	s.Require().Error(err)
	s.Require().Equal("unexpected status code received: expected 200-202 but got 502", err.Error())
}

func (s *httpSenderTestSuite) TestSendWithWhitelist() {
	sender, err := New(Config{
		DeviceExtID:      "5a4e67e8b917df79d757daad",
		Endpoint:         s.srv.URL + "/ingest",
		HTTPTimeout:      10 * time.Second,
		Method:           "POST",
		GetParameterName: "input",
		Schema:           "mosreg_v1_json",
		SensorWhitelist:  StringSet{"test_rd": struct{}{}, "another_test_rd": struct{}{}},
	})
	s.Require().NoError(err)

	s.handlerM.On(
		"HandlePOST",
		M{
			"jsonrpc": "2.0",
			"method":  "IOT.DSDATA.INSERTDATA",
			"params": M{
				"id":              "5a4e67e8b917df79d757daad",
				"timestamp":       "2021-09-03T11:13:14Z",
				"another_test_rd": 123.34,
			},
			"id": float64(1),
		},
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusBadGateway, echo.Map{"status": false, "transferID": 1234})
	}).Once()

	err = sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 0, time.UTC), nil, []sensors.Reading{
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

func (s *httpSenderTestSuite) TestSendPUT() {
	sender, err := New(Config{
		DeviceExtID:      "5a4e67e8b917df79d757daad",
		Endpoint:         s.srv.URL + "/ingest",
		HTTPTimeout:      10 * time.Second,
		Method:           "PUT",
		GetParameterName: "input",
		Schema:           "mosreg_v1_json",
		SensorWhitelist:  StringSet{"test_rd": struct{}{}, "another_test_rd": struct{}{}},
	})
	s.Require().NoError(err)

	s.handlerM.On(
		"HandlePUT",
		M{
			"jsonrpc": "2.0",
			"method":  "IOT.DSDATA.INSERTDATA",
			"params": M{
				"id":              "5a4e67e8b917df79d757daad",
				"timestamp":       "2021-09-03T11:13:14Z",
				"another_test_rd": 123.34,
				"test_rd":         123.34,
			},
			"id": float64(1),
		},
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusAccepted, echo.Map{"status": true, "transferID": 1234})
	}).Once()

	err = sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 0, time.UTC), nil, []sensors.Reading{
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

func (s *httpSenderTestSuite) TestSendGET() {
	sender, err := New(Config{
		DeviceExtID:      "5a4e67e8b917df79d757daad",
		Endpoint:         s.srv.URL + "/ingest",
		HTTPTimeout:      10 * time.Second,
		Method:           "GET",
		GetParameterName: "input",
		Schema:           "mosreg_v1_json",
		SensorWhitelist:  StringSet{"test_rd": struct{}{}, "another_test_rd": struct{}{}},
	})
	s.Require().NoError(err)

	s.handlerM.On(
		"HandleGET",
		M{
			"jsonrpc": "2.0",
			"method":  "IOT.DSDATA.INSERTDATA",
			"params": M{
				"id":              "5a4e67e8b917df79d757daad",
				"timestamp":       "2021-09-03T11:13:14Z",
				"another_test_rd": 123.34,
				"test_rd":         123.34,
			},
			"id": float64(1),
		},
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusAccepted, echo.Map{"status": true, "transferID": 1234})
	}).Once()

	err = sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 0, time.UTC), nil, []sensors.Reading{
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

func (s *httpSenderTestSuite) TestSendSchemaV2() {
	sender, err := New(Config{
		DeviceExtID:      "5a4e67e8b917df79d757daad",
		Endpoint:         s.srv.URL + "/ingest",
		HTTPTimeout:      10 * time.Second,
		Method:           "GET",
		GetParameterName: "input",
		Schema:           "mosreg_v2_json",
		SensorWhitelist:  StringSet{"test_rd": struct{}{}, "another_test_rd": struct{}{}},
	})
	s.Require().NoError(err)

	s.handlerM.On(
		"HandleGET",
		M{
			"id":        "5a4e67e8b917df79d757daad",
			"timestamp": "2021-09-03T11:13:14Z",
			"items": M{
				"test_rd":         123.34,
				"another_test_rd": 123.34,
			},
		},
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusAccepted, echo.Map{"status": true, "transferID": 1234})
	}).Once()

	err = sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 0, time.UTC), nil, []sensors.Reading{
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

func (s *httpSenderTestSuite) TestSendSchemaThingenix() {
	sender, err := New(Config{
		DeviceExtID:      "59e5149af0e94921cd108e8b",
		Endpoint:         s.srv.URL + "/ingest",
		HTTPTimeout:      10 * time.Second,
		Method:           "GET",
		GetParameterName: "input",
		Schema:           "thingenix",
		SensorWhitelist:  StringSet{"test_rd": struct{}{}, "another_test_rd": struct{}{}},
	})
	s.Require().NoError(err)

	s.handlerM.On(
		"HandleGET",
		M{
			"_id":       "59e5149af0e94921cd108e8b",
			"context":   "59e5149af0e94921cd108e8b",
			"timestamp": "2021-09-03T11:13:14Z",
			"loc":       []interface{}{12.34, 34.12},
			"items": M{
				"test_rd":         123.34,
				"another_test_rd": 123.34,
			},
		},
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusAccepted, echo.Map{"status": true, "transferID": 1234})
	}).Once()

	err = sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 0, time.UTC), &locators.LocationInfo{
		Latitude:  12.34,
		Longitude: 34.12,
	}, []sensors.Reading{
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

func (s *httpSenderTestSuite) TestSendWithHeaders() {
	sender, err := New(Config{
		DeviceExtID: "59e5149af0e94921cd108e8b",
		Endpoint:    s.srv.URL + "/headers",
		HTTPTimeout: 10 * time.Second,
		HTTPRequestHeaders: map[string]string{
			"Content-Type":  "application/blah",
			"X-Test-Header": "test-value blah/1.0",
		},
		Method:          "POST",
		Schema:          "thingenix",
		SensorWhitelist: StringSet{"test_rd": struct{}{}, "another_test_rd": struct{}{}},
	})
	s.Require().NoError(err)

	s.handlerM.On(
		"HandleHeaders",
		http.Header{
			"User-Agent":      []string{"ecomon.controller/1.0"},
			"Accept-Encoding": []string{"gzip"},
			"Content-Length":  []string{"178"},
			"Content-Type":    []string{"application/blah"},
			"X-Test-Header":   []string{"test-value blah/1.0"},
		},
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusAccepted, echo.Map{"status": true})
	}).Once()

	err = sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 0, time.UTC), &locators.LocationInfo{
		Latitude:  12.34,
		Longitude: 34.12,
	}, []sensors.Reading{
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

func (s *httpSenderTestSuite) TestPacketFragmentation() {
	sender, err := New(Config{
		DeviceExtID:         "5a4e67e8b917df79d757daad",
		Endpoint:            s.srv.URL + "/ingest",
		HTTPTimeout:         10 * time.Second,
		Method:              "POST",
		Schema:              "mosreg_v2_json",
		MaxSensorsPerPacket: 1,
	})
	s.Require().NoError(err)

	s.handlerM.On(
		"HandlePOST",
		M{
			"id":        "5a4e67e8b917df79d757daad",
			"timestamp": "2021-09-03T11:13:14Z",
			"items": M{
				"test_rd": 123.34,
			},
		},
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusAccepted, echo.Map{"status": "ok"})
	}).Once()

	s.handlerM.On(
		"HandlePOST",
		M{
			"id":        "5a4e67e8b917df79d757daad",
			"timestamp": "2021-09-03T11:13:14Z",
			"items": M{
				"another_test_rd": 34.123,
			},
		},
	).Return(func(c echo.Context) error {
		return c.JSON(http.StatusAccepted, echo.Map{"status": "ok"})
	}).Once()

	err = sender.Send(s.ctx, time.Date(2021, 9, 3, 11, 13, 14, 0, time.UTC), &locators.LocationInfo{
		Latitude:  12.34,
		Longitude: 34.12,
	}, []sensors.Reading{
		{
			Name:  "test_rd",
			Value: 123.34,
		},
		{
			Name:  "another_test_rd",
			Value: 34.123,
		},
	})
	s.Require().NoError(err)
}

// =================================
// Definitions
// =================================
type httpSenderTestSuite struct {
	suite.Suite

	ctx      context.Context
	cancelFn context.CancelFunc

	srv *httptest.Server

	handlerM *httpHandlerMock
}

func (s *httpSenderTestSuite) SetupTest() {
	s.ctx, s.cancelFn = context.WithTimeout(context.Background(), 10*time.Second)
	s.handlerM = &httpHandlerMock{}

	e := echo.New()
	e.Use(middleware.Logger())

	e.POST("/ingest", s.handlerM.HandlePOST)
	e.PUT("/ingest", s.handlerM.HandlePUT)
	e.GET("/ingest", s.handlerM.HandleGET)
	e.POST("/headers", s.handlerM.HandleHeaders)

	s.srv = httptest.NewServer(e)
}

func (s *httpSenderTestSuite) TearDownTest() {
	s.handlerM.AssertExpectations(s.T())
	s.cancelFn()
	s.srv.Close()
}

func TestRgisSenderTestSuite(t *testing.T) {
	suite.Run(t, &httpSenderTestSuite{})
}

type httpHandlerMock struct {
	mock.Mock
}

func (mo *httpHandlerMock) HandlePOST(c echo.Context) error {
	pm := make(map[string]interface{})
	if err := json.NewDecoder(c.Request().Body).Decode(&pm); err != nil {
		return err
	}

	args := mo.Called(pm)
	return args.Get(0).(func(echo.Context) error)(c)
}

func (mo *httpHandlerMock) HandlePUT(c echo.Context) error {
	pm := make(map[string]interface{})
	if err := json.NewDecoder(c.Request().Body).Decode(&pm); err != nil {
		return err
	}

	args := mo.Called(pm)
	return args.Get(0).(func(echo.Context) error)(c)
}

func (mo *httpHandlerMock) HandleGET(c echo.Context) error {
	pm := make(map[string]interface{})

	input, err := url.QueryUnescape(c.QueryParam("input"))
	if err != nil {
		return err
	}

	if err := json.NewDecoder(strings.NewReader(input)).Decode(&pm); err != nil {
		return err
	}

	args := mo.Called(pm)
	return args.Get(0).(func(echo.Context) error)(c)
}

func (mo *httpHandlerMock) HandleHeaders(c echo.Context) error {
	args := mo.Called(c.Request().Header)
	return args.Get(0).(func(echo.Context) error)(c)
}
