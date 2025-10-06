package kafka_service_runner

import "github.com/Shopify/sarama"

func newBatchWithSkips(
	msgs []*sarama.ConsumerMessage,
	shouldSkipPred func(*sarama.ConsumerMessage) bool,
) ([]BatchMessage, []BatchMessage) {
	toProcess := []BatchMessage{}
	wholeBatch := []BatchMessage{}

	for i, m := range msgs {
		bmsg := batchMessageFromMessage(m, i)
		wholeBatch = append(wholeBatch, bmsg)

		if shouldSkipPred(m) {
			bmsg.MarkSkip()
		} else {
			toProcess = append(toProcess, bmsg)
		}
	}

	return toProcess, wholeBatch
}
