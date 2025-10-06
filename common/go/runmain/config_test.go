package runmain

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

func (s *confTestSuite) TestDebugOptionsValidation() {
	conf := DebugOptions{
		LogLevel: "info",
	}

	s.NoError(conf.Validate())

	conf = DebugOptions{
		LogLevel: "unknown",
	}

	s.Error(conf.Validate())
}

type confTestSuite struct {
	suite.Suite
}

func TestConfTestSuite(t *testing.T) {
	suite.Run(t, &confTestSuite{})
}
