package robotstxt

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

type RobotsTxtBuilderTestSuite struct {
	suite.Suite
}

func (s *RobotsTxtBuilderTestSuite) TestAll() {
	r := NewBuilder().
		Deny("user-agent", "/").
		Deny("blah", "/blah", "/blah2").
		Allow("*", "/")

	s.Require().Equal(
		strings.Join([]string{
			"User-Agent: user-agent",
			"Disallow: /",
			"",
			"User-Agent: blah",
			"Disallow: /blah",
			"Disallow: /blah2",
			"",
			"User-Agent: *",
			"Allow: /"}, "\n"),
		r.String())

}

func TestRobotsTxtBuilderTestSuite(t *testing.T) {
	suite.Run(t, &RobotsTxtBuilderTestSuite{})
}
