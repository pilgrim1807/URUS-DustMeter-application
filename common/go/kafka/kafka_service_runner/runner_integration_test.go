package kafka_service_runner

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"urus.city/common/go/testing/docker/images"
	ktu "urus.city/common/go/testing/kafka"
	"urus.city/testutils/go/docker/wrappers/kafka"
)

func init() {
	// uncomment to see Sarama logs
	// sarama.Logger = log.New(os.Stderr, "", log.LstdFlags)
}

func (s *RunnerTestSuite) TestAll() {
	ctx, cancel := context.WithCancel(context.Background())

	s.ktu.CreateTopic("in")
	s.ktu.CreateTopic("retry")
	s.ktu.CreateTopic("dlq")

	cfg := Config{
		ServiceName:      "svc1",
		ConsumerGroupID:  "g1",
		KafkaAddrs:       []string{s.kafkaAddr},
		ProcessingDelay:  0,
		TopicIn:          []string{"in"},
		AllowRetries:     true,
		TopicRetry:       "retry",
		AllowDLQ:         true,
		TopicDLQ:         "dlq",
		BatchMaxMessages: 10,
		BatchInterval:    10 * time.Millisecond,
	}

	r, err := New(cfg)
	s.Require().NoError(err)

	datac := make(chan []byte, 1)
	svc := ServiceFn(func(ctx context.Context, batch []BatchMessage) error {
		msg := batch[0]
		datac <- msg.Message()
		msg.MarkRetry(fmt.Errorf("some recoverable/retryable err"))

		// will prevent another consumption attempt
		cancel()

		return nil
	})

	go func() {
		err := r.Run(ctx, svc)
		s.Require().NoError(err)
	}()

	publishedData := []byte(`hello`)

	s.ktu.SendMessage("in", publishedData)

	select {
	case receivedData := <-datac:
		s.Require().Equal(publishedData, receivedData)
	case <-time.After(10 * time.Second):
		s.FailNow("timeout getting data message")
	}

	// must call Stop() before creating new consumers with the same groupID
	// or there will be no messages delivered
	err = r.Stop()
	s.Require().NoError(err)

	s.ktu.RequireHasMessagesForGroup("retry", "anygroup123", [][]byte{publishedData})
}

type RunnerTestSuite struct {
	kafka     *kafka.ApplicationKafka
	kafkaAddr string

	ktu *ktu.KafkaTestUtils

	suite.Suite
}

func TestRunnerTestSuite(t *testing.T) {
	suite.Run(t, &RunnerTestSuite{})
}

func (s *RunnerTestSuite) SetupSuite() {
	var err error

	s.kafka, err = kafka.NewWithConfig(
		images.KafkaImage,
		images.ZookeeperImage,
		kafka.Config{
			AutoCreateTopics: false,
		},
	)
	s.Require().NoError(err)

	s.kafkaAddr, err = s.kafka.GetKafkaAddress()
	s.Require().NoError(err)

	s.ktu = ktu.New(s.T(), []string{s.kafkaAddr})
}

func (s *RunnerTestSuite) SetupTest() {
}

func (s *RunnerTestSuite) TearDownTest() {
	s.ktu.Reset()
}

func (s *RunnerTestSuite) TearDownSuite() {
	err := s.kafka.Close()
	s.Require().NoError(err)
}
