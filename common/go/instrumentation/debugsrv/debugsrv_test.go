package debugsrv

import (
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/suite"
)

type httpTestCase struct {
	url          string
	expectedCode int
}

type DebugSrvTestSuite struct {
	srv *httptest.Server
	ds  *DebugSrv

	suite.Suite
}

func (s *DebugSrvTestSuite) TestHttpEndpoints() {
	testCases := []httpTestCase{
		{
			url:          s.srv.URL + "/debug/pprof/cmdline",
			expectedCode: http.StatusOK,
		},
		{
			// seconds=1 is meaning here
			url:          s.srv.URL + "/debug/pprof/profile?seconds=1",
			expectedCode: http.StatusOK,
		},
		{
			url:          s.srv.URL + "/debug/pprof/symbol",
			expectedCode: http.StatusOK,
		},
		{
			url:          s.srv.URL + "/debug/pprof/trace",
			expectedCode: http.StatusOK,
		},
		{
			url:          s.srv.URL + "/metrics",
			expectedCode: http.StatusOK,
		},
		{
			url:          s.srv.URL,
			expectedCode: http.StatusOK,
		},
		{
			url:          s.srv.URL + "/application",
			expectedCode: http.StatusOK,
		},
	}

	s.runTestCases(testCases)
}

func (s *DebugSrvTestSuite) TestLivenessReadinessUndefined() {
	testCases := []httpTestCase{
		{
			url:          s.srv.URL + "/checks/liveness",
			expectedCode: http.StatusNotImplemented,
		},
		{
			url:          s.srv.URL + "/checks/readiness",
			expectedCode: http.StatusNotImplemented,
		},
	}

	s.runTestCases(testCases)
}

func (s *DebugSrvTestSuite) TestLivenessReadinessChecks() {
	s.ds.SetLivenessCheck(func() bool { return true })
	s.ds.SetReadinessCheck(func() bool { return false })

	testCases := []httpTestCase{
		{
			url:          s.srv.URL + "/checks/liveness",
			expectedCode: http.StatusOK,
		},
		{
			url:          s.srv.URL + "/checks/readiness",
			expectedCode: http.StatusServiceUnavailable,
		},
	}

	s.runTestCases(testCases)
}

func (s *DebugSrvTestSuite) runTestCases(testCases []httpTestCase) {
	for _, tCase := range testCases {
		req, err := http.NewRequest("GET", tCase.url, nil)
		s.Assert().NoError(err)

		c := http.Client{}
		resp, err := c.Do(req)
		s.Require().NoErrorf(err, "attempt to access %s", tCase.url)
		s.Assert().Equalf(tCase.expectedCode, resp.StatusCode, "attempt to access %s", tCase.url)
	}
}

func (s *DebugSrvTestSuite) TestVersionHandler() {
	req, err := http.NewRequest("GET", s.srv.URL+"/application", nil)
	s.Require().NoError(err)

	c := http.Client{}
	resp, err := c.Do(req)
	s.Require().NoError(err)

	v, err := ioutil.ReadAll(resp.Body)
	defer resp.Body.Close()
	s.Require().NoError(err)

	s.Require().Equal("testapp=test-version\n", string(v))
}

func (s *DebugSrvTestSuite) SetupTest() {
	s.ds = New("testapp", "test-version", ":1234")
	s.srv = httptest.NewServer(s.ds)
}

func (s *DebugSrvTestSuite) TearDownTest() {
	s.srv.Close()
}

func TestDebugSrvTestSuite(t *testing.T) {
	suite.Run(t, &DebugSrvTestSuite{})
}
