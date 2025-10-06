package fake

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"urus.city/common/go/logger"
)

type FakeLoggerTestSuite struct {
	suite.Suite
}

type logMessage struct {
	Body string `json:"body"`
}

func (s *FakeLoggerTestSuite) TestAll() {
	l := New()

	lMsg := logMessage{
		Body: "test log message",
	}
	j, err := json.Marshal(lMsg)
	s.Require().NoError(err)

	t, err := time.Parse(time.RFC3339, "2014-05-10T12:45:09Z")
	s.Require().NoError(err)

	initialMessage := logger.Message{
		Timestamp: t,
		Body:      j,
	}

	l.Store(&initialMessage)

	msgs := l.Messages()
	receivedMessage := msgs[0]

	s.Require().Equal(&initialMessage, receivedMessage)
}

func TestFakeLoggerTestSuite(t *testing.T) {
	suite.Run(t, &FakeLoggerTestSuite{})
}
