package random

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type RandomStringTestSuite struct {
	suite.Suite
}

func (s *RandomStringTestSuite) TestAll() {
	s1 := GenerateString(ALL, 10)
	s2 := GenerateString(ALL, 10)

	s.Require().Len(s1, 10)
	s.Require().Len(s2, 10)
	s.Require().NotEqual(s1, s2)
}

func TestRandomStringTestSuite(t *testing.T) {
	suite.Run(t, &RandomStringTestSuite{})
}
