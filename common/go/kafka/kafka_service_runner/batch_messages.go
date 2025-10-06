package kafka_service_runner

import (
	"time"

	"github.com/Shopify/sarama"
	log "github.com/sirupsen/logrus"
)

// BatchMessages reads messages from the given channel and calls the callback function with an accumulated batch of messages.
// The callback is called when one of the following happens:
// 1. maxDuration time has passed
// 2. maxMessages messages have been accumulated
func BatchMessages(
	msgsc <-chan *sarama.ConsumerMessage,
	h func([]*sarama.ConsumerMessage) error,
	maxDuration time.Duration,
	maxMessages int,
) error {
	bulk := newBulk(maxMessages)

	var timer *time.Timer
	var timerc <-chan time.Time
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	resetTimer := func() {
		if maxDuration != time.Duration(0) {
			if timer != nil {
				timer.Stop()
			}

			timer = time.NewTimer(maxDuration)
			timerc = timer.C
		}
	}

	resetTimer()

	for {
		var toProcess []*sarama.ConsumerMessage
		done := false
		timerNeedsResetting := false

		select {
		case m, ok := <-msgsc:
			if ok {
				toProcess, timerNeedsResetting = bulk.push(m)
				done = false
			} else {
				toProcess = bulk.flush()
				done = true
			}

		case <-timerc:
			toProcess = bulk.flush()
			timerNeedsResetting = true
		}

		if len(toProcess) > 0 {
			log.Debugf("[KSR] processing batch of %v msgs", len(toProcess))
			err := h(toProcess)
			if err != nil {
				return err
			}
		}

		if done {
			break
		}

		if timerNeedsResetting {
			resetTimer()
		}
	}

	return nil
}
