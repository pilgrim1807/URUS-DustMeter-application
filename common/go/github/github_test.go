package github

import (
	"net/http"
	"net/http/httptest"
	"testing"

	echo "github.com/labstack/echo/v4"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

func (s *GithubClientTestSuite) TestBlah() {
	c := NewWithEndpoint("testusername", "testtoken", s.srv.URL)

	s.handlers.On("Commits", "labstack", "echo").Return(http.StatusOK, []echo.Map{
		{
			"sha": "deadbeef",
			"commit": echo.Map{
				"message": "test #1",
			},
		},
		{
			"sha": "deadpork",
			"commit": echo.Map{
				"message": "test #2",
			},
		},
	}).Once()

	commits, err := c.GetCommits("https://github.com/labstack/echo.git")
	s.Require().NoError(err)
	s.Require().Equal([]Commit{
		{
			SHA:     "deadbeef",
			Message: "test #1",
		},
		{
			SHA:     "deadpork",
			Message: "test #2",
		},
	}, commits)
}

// =================================
// Definitions
// =================================
type GithubClientTestSuite struct {
	suite.Suite

	srv      *httptest.Server
	handlers *handlerMock
}

func (s *GithubClientTestSuite) SetupTest() {
	s.handlers = newHandlerMock()

	e := echo.New()
	e.GET("/repos/:username/:repository/commits", s.handlers.Commits)

	s.srv = httptest.NewServer(e)
}

func (s *GithubClientTestSuite) TearDownTest() {
	s.handlers.AssertExpectations(s.T())
	s.srv.Close()
}

func TestGithubClientTestSuite(t *testing.T) {
	suite.Run(t, &GithubClientTestSuite{})
}

type handlerMock struct {
	mock.Mock
}

func newHandlerMock() *handlerMock {
	return &handlerMock{}
}

func (m *handlerMock) Commits(c echo.Context) error {
	username := c.Param("username")
	repository := c.Param("repository")

	args := m.Called(username, repository)

	statusCode := args.Get(0).(int)
	payload := args.Get(1).([]echo.Map)

	return c.JSON(statusCode, payload)
}
