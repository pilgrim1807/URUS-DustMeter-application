package kafka

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/Shopify/sarama"
	"github.com/stretchr/testify/suite"

	"urus.city/common/go/logger"
	"urus.city/common/go/testing/docker/images"
	"urus.city/testutils/go/docker/wrappers/kafka"
)

type KafkaLoggerTestSuite struct {
	kafkaApp *kafka.ApplicationKafka
	suite.Suite
}

type logMessage struct {
	Body string `json:"body"`
}

func (s *KafkaLoggerTestSuite) TestAll() {
	addr, err := s.kafkaApp.GetKafkaAddress()
	s.Require().NoError(err)

	lMsg := logMessage{
		Body: "test log message",
	}
	j, err := json.Marshal(lMsg)
	s.Require().NoError(err)

	l, err := New([]string{addr}, "test_topic")
	s.Require().NoError(err)

	var msgs []*logger.Message
	for i := 1; i <= 59; i++ {
		msg := &logger.Message{
			Timestamp: s.mkTime(fmt.Sprintf("2014-05-10T12:45:%02dZ", i)),
			Body:      j,
		}
		msgs = append(msgs, msg)

		l.Store(msg)
	}

	consumer, err := sarama.NewConsumer([]string{addr}, nil)
	s.Require().NoError(err)

	cp, err := consumer.ConsumePartition("test_topic", 0, 0)
	s.Require().NoError(err)

	var receivedMsgs []*logger.Message
	for i := 1; i <= 59; i++ {
		msg := &sarama.ConsumerMessage{}
		select {
		case msg = <-cp.Messages():
		case <-time.After(60 * time.Second):
			s.Require().NoError(errors.New("Timeout received on consuming logging topic"))
		}

		m := &logger.Message{}
		err = json.Unmarshal(msg.Value, m)
		s.Require().NoError(err)

		receivedMsgs = append(receivedMsgs, m)
	}

	s.Assert().Equal(msgs, receivedMsgs)
}

func (s *KafkaLoggerTestSuite) mkTime(t string) time.Time {
	tt, err := time.Parse(time.RFC3339, t)
	s.Require().NoError(err)
	return tt
}

func (s *KafkaLoggerTestSuite) SetupTest() {
	var err error
	s.kafkaApp, err = kafka.New(images.KafkaImage, images.ZookeeperImage)
	s.Require().NoError(err)

	sarama.Logger = log.New(os.Stdout, "sarama", 0)
}

func (s *KafkaLoggerTestSuite) TearDownTest() {
	err := s.kafkaApp.Close()
	s.Require().NoError(err)
}

func TestKafkaLoggerTestSuite(t *testing.T) {
	suite.Run(t, &KafkaLoggerTestSuite{})
}
