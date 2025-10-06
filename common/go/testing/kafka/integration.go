package kafka

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Shopify/sarama"

	"github.com/stretchr/testify/require"
)

// KafkaTestUtils ...
type KafkaTestUtils struct {
	t             *testing.T
	r             *require.Assertions
	adm           sarama.ClusterAdmin
	client        sarama.Client
	createdTopics []string
}

// New ...
func New(t *testing.T, addrs []string) *KafkaTestUtils {
	r := require.New(t)

	config := sarama.NewConfig()
	config.Version = sarama.V2_1_0_0
	config.Consumer.Offsets.Initial = sarama.OffsetOldest
	config.Producer.Return.Errors = true
	config.Producer.Return.Successes = true
	config.Producer.Partitioner = sarama.NewManualPartitioner

	client, err := sarama.NewClient(addrs, config)
	r.NoError(err)

	// FIXME: sometimes it fails complaining it can't find a controller...
	adm, err := sarama.NewClusterAdmin(addrs, config)
	r.NoError(err)

	return &KafkaTestUtils{
		t:      t,
		r:      r,
		adm:    adm,
		client: client,
	}
}

// CreateTopic ...
func (ktu *KafkaTestUtils) CreateTopic(topicName string) {
	fmt.Printf("KafkaTestUtils: creating topic '%s'\n", topicName)

	err := ktu.adm.CreateTopic(
		topicName,
		&sarama.TopicDetail{
			NumPartitions:     1,
			ReplicationFactor: 1,
		},
		false,
	)
	ktu.createdTopics = append(ktu.createdTopics, topicName)
	ktu.r.NoError(err)
}

// CreateTopicWithDetail ...
func (ktu *KafkaTestUtils) CreateTopicWithDetail(topicName string, detail *sarama.TopicDetail) {
	fmt.Printf("KafkaTestUtils: creating topic '%s'\n", topicName)

	err := ktu.adm.CreateTopic(topicName, detail, false)
	ktu.createdTopics = append(ktu.createdTopics, topicName)
	ktu.r.NoError(err)
}

// SendMessage ...
func (ktu *KafkaTestUtils) SendMessage(topicName string, data []byte) {
	fmt.Printf("KafkaTestUtils: sending message to topic '%s'\n", topicName)

	p, err := sarama.NewSyncProducerFromClient(ktu.client)
	ktu.r.NoError(err)
	defer p.Close()

	_, _, err = p.SendMessage(&sarama.ProducerMessage{
		Topic: topicName,
		Value: sarama.ByteEncoder(data),
	})
	ktu.r.NoError(err)
}

// SendMessageToPartition ...
func (ktu *KafkaTestUtils) SendMessageToPartition(topicName string, timestamp time.Time, partition int32, data []byte) {
	fmt.Printf("KafkaTestUtils: sending message to topic '%s', partition `%d`\n", topicName, partition)

	p, err := sarama.NewSyncProducerFromClient(ktu.client)
	ktu.r.NoError(err)
	defer p.Close()

	_, _, err = p.SendMessage(&sarama.ProducerMessage{
		Topic:     topicName,
		Value:     sarama.ByteEncoder(data),
		Partition: partition,
		Timestamp: timestamp,
	})
	ktu.r.NoError(err)
}

// RequireNoMessagesForGroup ...
func (ktu *KafkaTestUtils) RequireNoMessagesForGroup(topicName string, consumerGroupID string) {
	msgc, cleanup := ktu.consumeToChannel(topicName, consumerGroupID)
	defer cleanup()

	start := time.Now()
	select {
	case msg := <-msgc:
		ktu.r.FailNow(
			"expected no messages but got some",
			"(in %v) topic: '%s' group id: '%v', message: '%v'",
			time.Since(start), topicName, consumerGroupID, string(msg.Value),
		)

	case <-time.After(10 * time.Second):
		// no msg, ok
	}
}

// RequireHasMessagesForGroup ...
func (ktu *KafkaTestUtils) RequireHasMessagesForGroup(topicName string, consumerGroupID string, expMsgs [][]byte) {
	msgc, cleanup := ktu.consumeToChannel(topicName, consumerGroupID)
	defer cleanup()

	msgs := make([][]byte, 0, len(expMsgs))
	for i := range expMsgs {
		start := time.Now()
		select {
		case msg := <-msgc:
			msgs = append(msgs, msg.Value)

		case <-time.After(10 * time.Second):
			ktu.r.FailNow(
				"timeout getting message",
				"(in %v) #%v topic: '%s' group id: '%v'",
				time.Since(start), i, topicName, consumerGroupID,
			)
		}
	}

	ktu.r.Equal(expMsgs, msgs)
}

// RequireHasMessagesInPartition ...
func (ktu *KafkaTestUtils) RequireHasMessagesInPartition(topicName string, partition int32, expMsgs [][]byte) {
	consumer, err := sarama.NewConsumerFromClient(ktu.client)
	ktu.r.NoError(err)

	defer func() {
		err := consumer.Close()
		ktu.r.NoError(err)
	}()

	maxOffset, err := ktu.client.GetOffset(topicName, partition, sarama.OffsetNewest)
	ktu.r.NoError(err)
	ktu.r.Greater(maxOffset, int64(0))

	pc, err := consumer.ConsumePartition(topicName, partition, sarama.OffsetOldest)
	ktu.r.NoError(err)
	defer func() {
		err := pc.Close()
		ktu.r.NoError(err)
	}()

	var msgs [][]byte

	for i := 0; i < int(maxOffset); i++ {
		select {
		case err := <-pc.Errors():
			ktu.r.NoError(err)
		case msg := <-pc.Messages():
			msgs = append(msgs, msg.Value)
		case <-time.After(10 * time.Second):
			panic("timeout (10s) awaiting for new message from consumer")
		}
	}

	ktu.r.Equal(expMsgs, msgs)
}

// Reset ...
func (ktu *KafkaTestUtils) Reset() {
	fmt.Printf("KafkaTestUtils: resetting\n")

	for _, t := range ktu.createdTopics {
		fmt.Printf("KafkaTestUtils: removing topic '%s'\n", t)

		err := ktu.adm.DeleteTopic(t)
		ktu.r.NoError(err)
	}

	ktu.createdTopics = nil
}

func (ktu *KafkaTestUtils) consumeToChannel(topicName string, consumerGroupID string) (<-chan *sarama.ConsumerMessage, func()) {
	cg, err := sarama.NewConsumerGroupFromClient(consumerGroupID, ktu.client)
	ktu.r.NoError(err)

	msgc := make(chan *sarama.ConsumerMessage, 100)
	fn := func(sess sarama.ConsumerGroupSession, msg *sarama.ConsumerMessage) {
		msgc <- msg
	}

	go func() {
		err = cg.Consume(context.Background(), []string{topicName}, cgFnHandler(fn))
		ktu.r.NoError(err)
	}()

	return msgc, func() { ktu.r.NoError(cg.Close()) }
}

type cgFnHandler func(sess sarama.ConsumerGroupSession, msg *sarama.ConsumerMessage)

// Setup ...
func (h cgFnHandler) Setup(sess sarama.ConsumerGroupSession) error {
	return nil
}

// Cleanup ...
func (h cgFnHandler) Cleanup(sess sarama.ConsumerGroupSession) error {
	return nil
}

// ConsumeClaim ...
func (h cgFnHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		h(sess, msg)
	}
	return nil
}
