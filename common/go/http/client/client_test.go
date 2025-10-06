package client

import (
	"bytes"
	"context"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	echo "github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

const (
	// defaultResponseStatusCode is not set to http.StatusOk because it's default HTTP server status
	// which actually doens't allow to understand if the query was actualy handled via particular
	// handler or http server's default handler
	defaultResponseStatusCode = http.StatusAccepted

	binaryURI        = "/binary/test"
	binaryPayloadURI = "/binary_payload/test"
	errorsURI        = "/errors/test"
	jsonPayloadURI   = "/json_payload/test"
	jsonURI          = "/json/test"
	headersURI       = "/headers/test"
	errorMessagesURI = "/error_messages/test"
	responseURI      = "/response/test"
)

var (
	supportedMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
)

func (s *clientTestSuite) TestTrivialJSONRequests() {
	type response struct {
		Message string `json:"message"`
	}

	var resp response
	for _, method := range supportedMethods {
		s.handlersM.On("handleJSON", method, jsonURI).Return(defaultResponseStatusCode, echo.Map{"message": fmt.Sprintf("test %s response", method)}).Once()

		err := s.withMethod(method, jsonURI).JSON().DoWithContext(s.ctx, nil, &resp, nil)
		s.Require().NoError(err)
		s.Require().Equal(response{
			Message: fmt.Sprintf("test %s response", method),
		}, resp)
	}
}

func (s *clientTestSuite) TestTrivialBinaryRequestsWithBytesSlice() {
	for _, method := range supportedMethods {
		var resp []byte

		s.handlersM.On("handleBinary", method, binaryURI).Return(defaultResponseStatusCode, "text/plain", []byte(fmt.Sprintf("test %s response", method))).Once()

		err := s.withMethod(method, binaryURI).Binary().DoWithContext(s.ctx, nil, &resp, nil)
		s.Require().NoError(err)
		s.Require().Equal(fmt.Sprintf("test %s response", method), string(resp))
	}
}

func (s *clientTestSuite) TestTrivialBinaryRequestsWithIOWriter() {
	for _, method := range supportedMethods {
		var resp bytes.Buffer

		s.handlersM.On("handleBinary", method, binaryURI).Return(defaultResponseStatusCode, "text/plain", []byte(fmt.Sprintf("test %s response", method))).Once()

		err := s.withMethod(method, binaryURI).Binary().DoWithContext(s.ctx, nil, &resp, nil)
		s.Require().NoError(err)
		s.Require().Equal(fmt.Sprintf("test %s response", method), resp.String())
	}
}

func (s *clientTestSuite) TestTrivialBinaryRequestsUnexpectedType() {
	for _, method := range supportedMethods {
		var resp string

		s.handlersM.On("handleBinary", method, binaryURI).Return(defaultResponseStatusCode, "text/plain", []byte(fmt.Sprintf("test %s response", method))).Once()

		err := s.withMethod(method, binaryURI).Binary().DoWithContext(s.ctx, nil, &resp, nil)
		s.Require().Error(err)
		s.Require().Equal("only *[]byte and io.Writer are supported to fill by binary handler but *string passed", err.Error())
	}
}

func (s *clientTestSuite) TestHeaders() {
	type testCase struct {
		name       string
		action     func(Client) Client
		expHeaders header
	}

	tcs := []testCase{
		{
			name: "basic auth",
			action: func(c Client) Client {
				return c.BasicAuth("user", "password")
			},
			expHeaders: hdr().set("Authorization", "Basic dXNlcjpwYXNzd29yZA=="),
		},
		{
			name: "bearer auth",
			action: func(c Client) Client {
				return c.BearerAuth("blah")
			},
			expHeaders: hdr().set("Authorization", "Bearer blah"),
		},
		{
			name: "Binary",
			action: func(c Client) Client {
				return c.Binary()
			},
			expHeaders: hdr(),
		},
		{
			name: "custom heaader",
			action: func(c Client) Client {
				return c.SetHeader("X-Custom-Header", "test value")
			},
			expHeaders: hdr().set("X-Custom-Header", "test value"),
		},
		{
			name: "JSON",
			action: func(c Client) Client {
				return c.JSON()
			},
			expHeaders: hdr().
				set("Content-Type", "application/json").
				set("Accept", "application/json"),
		},
		{
			name: "OAuth",
			action: func(c Client) Client {
				return c.OAuth("testtoken")
			},
			expHeaders: hdr().set("Authorization", "OAuth testtoken"),
		},
		{
			name: "user agent",
			action: func(c Client) Client {
				return c.UserAgent("testclinet/1.0a1")
			},
			expHeaders: hdr().set("User-Agent", "testclinet/1.0a1"),
		},
	}

	for _, tc := range tcs {
		for _, method := range supportedMethods {
			s.T().Run(tc.name, func(t *testing.T) {
				expHeaders := tc.expHeaders.bld()
				switch method {
				case "POST", "PUT":
					expHeaders.Set("Content-Length", "0")
				}

				s.handlersM.On("handleHeaders", method, headersURI, expHeaders).Return().Once()

				err := tc.action(s.withMethod(method, headersURI).Binary()).DoWithContext(s.ctx, nil, nil, nil)
				s.Require().NoError(err)
			})
		}
	}
}

func (s *clientTestSuite) TestResponseErrorStatusCodesHandling() {
	type testCase struct {
		statusCode int
		expError   error
	}

	tcs := []testCase{
		{
			statusCode: http.StatusBadRequest,
			expError:   ErrBadRequest,
		},
		{
			statusCode: http.StatusUnauthorized,
			expError:   ErrUnauthorized,
		},
		{
			statusCode: http.StatusForbidden,
			expError:   ErrForbidden,
		},
		{
			statusCode: http.StatusNotFound,
			expError:   ErrNotFound,
		},
		{
			statusCode: http.StatusMethodNotAllowed,
			expError:   ErrMethodNotAllowed,
		},
		{
			statusCode: http.StatusConflict,
			expError:   ErrDataConflict,
		},
		{
			statusCode: http.StatusInternalServerError,
			expError:   ErrServerError,
		},
		{
			statusCode: http.StatusNotImplemented,
			expError:   ErrNotImplemented,
		},
		{
			statusCode: http.StatusServiceUnavailable,
			expError:   ErrTemporaryUnavailable,
		},
	}

	for _, tc := range tcs {
		for _, method := range supportedMethods {
			s.T().Run(fmt.Sprintf("%s %d error", method, tc.statusCode), func(t *testing.T) {
				s.handlersM.On("handleErrors", method, errorsURI).Return(tc.statusCode).Once()

				err := s.withMethod(method, errorsURI).Binary().DoWithContext(s.ctx, nil, nil, nil)
				s.Require().Error(err)
				s.Require().Equal(tc.expError, err)
			})
		}
	}
}

func (s *clientTestSuite) TestClientImmutability() {
	type testCase struct {
		name string
		f    func(Client) Client
	}

	tcs := []testCase{
		{
			name: "base",
			f: func(c Client) Client {
				return c.Base("http://test.com")
			},
		},
		{
			name: "basic auth",
			f: func(c Client) Client {
				return c.BasicAuth("test", "password")
			},
		},
		{
			name: "bearer auth",
			f: func(c Client) Client {
				return c.BearerAuth("blah")
			},
		},
		// Not tested because they will fire false positive
		// since it's default format so completely clean
		// client instance is exactly with binary format
		// already set and copy on clean client will produce
		// exactly the same object. So skipping ...
		//
		// Left commented in memory of hope for better world with
		// ability to easy test such things in Go.
		//
		// {
		// 	name: "binary",
		// 	f: func(c Client) Client {
		// 		return c.Binary()
		// 	},
		// },
		// {
		// 	name: "copy",
		// 	f: func(c Client) Client {
		// 		return c.Copy()
		// 	},
		// },
		{
			name: "delete",
			f: func(c Client) Client {
				return c.Delete("/url")
			},
		},
		{
			name: "get",
			f: func(c Client) Client {
				return c.Get("/url")
			},
		},
		{
			name: "json",
			f: func(c Client) Client {
				return c.JSON()
			},
		},
		{
			name: "oauth",
			f: func(c Client) Client {
				return c.OAuth("testtoken")
			},
		},
		{
			name: "path",
			f: func(c Client) Client {
				return c.Path("/url")
			},
		},
		{
			name: "post",
			f: func(c Client) Client {
				return c.Post("/url")
			},
		},
		{
			name: "put",
			f: func(c Client) Client {
				return c.Put("/url")
			},
		},
		{
			name: "options",
			f: func(c Client) Client {
				return c.Options("/url")
			},
		},
		{
			name: "set format",
			f: func(c Client) Client {
				return c.SetFormat(255)
			},
		},
		{
			name: "set header",
			f: func(c Client) Client {
				return c.SetHeader("test", "value")
			},
		},
		{
			name: "user agent",
			f: func(c Client) Client {
				return c.UserAgent("blah/1.0")
			},
		},
	}

	cli := New()
	for _, tc := range tcs {
		sample := tc.f(cli)
		s.Require().NotEqual(cli, sample, tc.name)
		s.Require().Equal(New(), cli, tc.name)
	}
}

func (s *clientTestSuite) TestErrorProcessing() {
	type errorMessage struct {
		Message string `json:"message"`
	}

	var resp errorMessage
	for _, method := range supportedMethods {
		s.handlersM.On("handleErrorMessages", method, errorMessagesURI).Return(http.StatusBadRequest, echo.Map{"message": fmt.Sprintf("test %s error message", method)}).Once()

		err := s.withMethod(method, errorMessagesURI).JSON().DoWithContext(s.ctx, nil, nil, &resp)
		s.Require().Error(err)
		s.Require().Equal(errorMessage{
			Message: fmt.Sprintf("test %s error message", method),
		}, resp)
	}
}

func (s *clientTestSuite) TestJSONPayload() {
	type payload struct {
		Message string `json:"message"`
	}

	// Normally GET & DELETE should not provide any payload but RFC2616 doesn't deny that explicitly
	for _, method := range supportedMethods {
		var (
			pl = payload{
				Message: fmt.Sprintf("test %s response", method),
			}
			resp payload
		)

		s.handlersM.On("handleJSONPayload", method, jsonPayloadURI).Return(defaultResponseStatusCode).Once()

		err := s.withMethod(method, jsonPayloadURI).JSON().DoWithContext(s.ctx, pl, &resp, nil)
		s.Require().NoError(err)
		s.Require().Equal(pl, resp)
	}
}

func (s *clientTestSuite) TestBinaryPayload() {
	// Normally GET & DELETE should not provide any payload but RFC2616 doesn't deny that explicitly
	for _, method := range supportedMethods {
		payloads := []interface{}{
			[]byte(fmt.Sprintf("test %s response", method)),
			bytes.NewReader([]byte(fmt.Sprintf("test %s response", method))),
		}

		for _, pl := range payloads {
			var resp bytes.Buffer
			s.handlersM.On("handleBinaryPayload", method, binaryPayloadURI).Return(defaultResponseStatusCode).Once()

			err := s.withMethod(method, binaryPayloadURI).Binary().DoWithContext(s.ctx, pl, &resp, nil)
			s.Require().NoError(err)
			s.Require().Equal(fmt.Sprintf("test %s response", method), resp.String())
		}
	}
}

func (s *clientTestSuite) TestResponse() {
	type testCase struct {
		name   string
		action func(Client) Client
	}

	tcs := []testCase{
		{
			name:   "basic auth",
			action: func(c Client) Client { return c.BasicAuth("test", "test") },
		},
		{
			name:   "bearer auth",
			action: func(c Client) Client { return c.BearerAuth("testtoken") },
		},
		{
			name:   "binary",
			action: func(c Client) Client { return c.Binary() },
		},
		{
			name:   "copy",
			action: func(c Client) Client { return c.Copy() },
		},
		{
			name:   "JSON",
			action: func(c Client) Client { return c.JSON() },
		},
		{
			name:   "testtoken",
			action: func(c Client) Client { return c.OAuth("testtoken") },
		},
		{
			name:   "set-header",
			action: func(c Client) Client { return c.SetHeader("X-Custom-Header", "custom-header-value") },
		},
		{
			name:   "user-agent",
			action: func(c Client) Client { return c.UserAgent("testapp/1.0") },
		},
	}

	for _, tc := range tcs {
		for _, method := range supportedMethods {
			s.T().Run(tc.name, func(t *testing.T) {
				s.handlersM.On("handleResponse", method, responseURI).Return(fmt.Sprintf("test %s response", method)).Once()

				cli := tc.action(s.withMethod(method, responseURI))

				resp, err := cli.DoResponseWithContext(s.ctx, nil)
				s.Require().NoError(err)
				defer resp.Body.Close()

				data, err := ioutil.ReadAll(resp.Body)
				s.Require().NoError(err)
				s.Require().Equal(fmt.Sprintf("test %s response", method), string(data))
			})
		}
	}
}

// =================================
// Definitions
// =================================
type clientTestSuite struct {
	suite.Suite

	ctx    context.Context
	cancel context.CancelFunc

	cli       Client
	srv       *httptest.Server
	handlersM *handlersMock
}

func (s *clientTestSuite) SetupSuite() {
	log.SetLevel(log.TraceLevel)
}

func (s *clientTestSuite) SetupTest() {
	s.handlersM = newHandlersMock()

	e := echo.New()
	e.Use(middleware.Logger())

	e.GET(jsonURI, s.handlersM.handleJSON)
	e.POST(jsonURI, s.handlersM.handleJSON)
	e.PUT(jsonURI, s.handlersM.handleJSON)
	e.DELETE(jsonURI, s.handlersM.handleJSON)
	e.OPTIONS(jsonURI, s.handlersM.handleJSON)

	e.GET(binaryURI, s.handlersM.handleBinary)
	e.POST(binaryURI, s.handlersM.handleBinary)
	e.PUT(binaryURI, s.handlersM.handleBinary)
	e.DELETE(binaryURI, s.handlersM.handleBinary)
	e.OPTIONS(binaryURI, s.handlersM.handleBinary)

	e.GET(headersURI, s.handlersM.handleHeaders)
	e.POST(headersURI, s.handlersM.handleHeaders)
	e.PUT(headersURI, s.handlersM.handleHeaders)
	e.DELETE(headersURI, s.handlersM.handleHeaders)
	e.OPTIONS(headersURI, s.handlersM.handleHeaders)

	e.GET(errorsURI, s.handlersM.handleErrors)
	e.POST(errorsURI, s.handlersM.handleErrors)
	e.PUT(errorsURI, s.handlersM.handleErrors)
	e.DELETE(errorsURI, s.handlersM.handleErrors)
	e.OPTIONS(errorsURI, s.handlersM.handleErrors)

	e.GET(errorMessagesURI, s.handlersM.handleErrorMessages)
	e.POST(errorMessagesURI, s.handlersM.handleErrorMessages)
	e.PUT(errorMessagesURI, s.handlersM.handleErrorMessages)
	e.DELETE(errorMessagesURI, s.handlersM.handleErrorMessages)
	e.OPTIONS(errorMessagesURI, s.handlersM.handleErrorMessages)

	e.GET(jsonPayloadURI, s.handlersM.handleJSONPayload)
	e.POST(jsonPayloadURI, s.handlersM.handleJSONPayload)
	e.PUT(jsonPayloadURI, s.handlersM.handleJSONPayload)
	e.DELETE(jsonPayloadURI, s.handlersM.handleJSONPayload)
	e.OPTIONS(jsonPayloadURI, s.handlersM.handleJSONPayload)

	e.GET(binaryPayloadURI, s.handlersM.handleBinaryPayload)
	e.POST(binaryPayloadURI, s.handlersM.handleBinaryPayload)
	e.PUT(binaryPayloadURI, s.handlersM.handleBinaryPayload)
	e.DELETE(binaryPayloadURI, s.handlersM.handleBinaryPayload)
	e.OPTIONS(binaryPayloadURI, s.handlersM.handleBinaryPayload)

	e.GET(responseURI, s.handlersM.handleResponse)
	e.POST(responseURI, s.handlersM.handleResponse)
	e.PUT(responseURI, s.handlersM.handleResponse)
	e.DELETE(responseURI, s.handlersM.handleResponse)
	e.OPTIONS(responseURI, s.handlersM.handleResponse)

	s.srv = httptest.NewServer(e)

	s.cli = New().Base(s.srv.URL)
	s.ctx, s.cancel = context.WithTimeout(context.Background(), 30*time.Second)
}
func (s *clientTestSuite) TearDownTest() {
	s.srv.Close()
	s.cancel()

	s.handlersM.AssertExpectations(s.T())
}

func TestClientTestSuite(t *testing.T) {
	suite.Run(t, &clientTestSuite{})
}

type handlersMock struct {
	mock.Mock
}

func newHandlersMock() *handlersMock {
	return &handlersMock{}
}

func (m *handlersMock) handleJSON(c echo.Context) error {
	args := m.Called(c.Request().Method, c.Request().RequestURI)
	return c.JSON(args.Get(0).(int), args.Get(1))
}

func (m *handlersMock) handleBinary(c echo.Context) error {
	args := m.Called(c.Request().Method, c.Request().RequestURI)
	return c.Blob(args.Get(0).(int), args.Get(1).(string), args.Get(2).([]byte))
}

func (m *handlersMock) handleHeaders(c echo.Context) error {
	m.Called(c.Request().Method, c.Request().RequestURI, c.Request().Header)
	return c.NoContent(defaultResponseStatusCode)
}

func (m *handlersMock) handleErrors(c echo.Context) error {
	args := m.Called(c.Request().Method, c.Request().RequestURI)
	return c.NoContent(args.Get(0).(int))
}

func (m *handlersMock) handleErrorMessages(c echo.Context) error {
	args := m.Called(c.Request().Method, c.Request().RequestURI)
	return c.JSON(args.Get(0).(int), args.Get(1))
}

func (m *handlersMock) handleJSONPayload(c echo.Context) error {
	type payload struct {
		Message string `json:"message"`
	}

	var pl payload
	err := c.Bind(&pl)
	if err != nil {
		return err
	}

	args := m.Called(c.Request().Method, c.Request().RequestURI)
	return c.JSON(args.Get(0).(int), pl)
}

func (m *handlersMock) handleBinaryPayload(c echo.Context) error {
	payload, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		return err
	}
	defer c.Request().Body.Close()

	args := m.Called(c.Request().Method, c.Request().RequestURI)
	return c.Blob(args.Get(0).(int), "text/plain", payload)
}

func (m *handlersMock) handleResponse(c echo.Context) error {
	args := m.Called(c.Request().Method, c.Request().RequestURI)
	return c.Blob(defaultResponseStatusCode, "text/plain", []byte(args.Get(0).(string)))
}

func (s *clientTestSuite) withMethod(method, path string) Client {
	switch method {
	case "GET":
		return s.cli.Get(path)
	case "POST":
		return s.cli.Post(path)
	case "PUT":
		return s.cli.Put(path)
	case "DELETE":
		return s.cli.Delete(path)
	case "OPTIONS":
		return s.cli.Options(path)
	default:
		panic("unknown method passed: " + method)
	}
}

type header http.Header

func hdr() header {
	return header{
		"Accept-Encoding": []string{"gzip"},
		"User-Agent":      []string{"Go-http-client/1.1"},
	}
}

func (h header) set(k, v string) header {
	h[k] = []string{v}
	return h
}

func (h header) bld() http.Header {
	return http.Header(h).Clone()
}
