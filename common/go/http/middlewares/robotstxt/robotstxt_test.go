package robotstxt

import (
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/suite"
)

type RobotsTxtTestSuite struct {
	suite.Suite
}

func (s *RobotsTxtTestSuite) TestRobotsTxt() {
	m := New(RobotsDenyAll)
	srv := httptest.NewServer(m.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("OK"))
	})))
	defer srv.Close()

	body, status, err := getPath(srv.URL + "/robots.txt")
	s.Require().NoError(err)
	s.Require().Equal(http.StatusOK, status)
	s.Require().Equal([]byte(RobotsDenyAll), body)
}

func (s *RobotsTxtTestSuite) TestAnyOtherPath() {
	m := New(RobotsDenyAll)
	srv := httptest.NewServer(m.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("OK"))
	})))
	defer srv.Close()

	pathSamples := []string{
		"/",
		"/test",
		"/robots.txt/test",
		"/test/robots.txt",
		"/robots.css",
	}

	for _, sample := range pathSamples {
		body, status, err := getPath(srv.URL + sample)
		s.Require().NoError(err)
		s.Require().Equal(http.StatusAccepted, status)
		s.Require().Equal([]byte("OK"), body)
	}
}

func TestRobotsTxtTestSuite(t *testing.T) {
	suite.Run(t, &RobotsTxtTestSuite{})
}

func getPath(url string) (body []byte, status int, err error) {
	c := http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, 0, err
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, 0, err
	}

	result, err := ioutil.ReadAll(resp.Body)
	defer resp.Body.Close()
	if err != nil {
		return nil, 0, err
	}

	return result, resp.StatusCode, nil
}
