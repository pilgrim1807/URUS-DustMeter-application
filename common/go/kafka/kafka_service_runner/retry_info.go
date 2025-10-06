package kafka_service_runner

import (
	"bytes"
	"encoding/json"

	"github.com/Shopify/sarama"
	log "github.com/sirupsen/logrus"
)

var retryInfoHeaderKey = []byte("ksr-retry-info")

type ServiceError struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

type RetryInfo struct {
	Attempts   int            `json:"attempts"`
	LastErrors []ServiceError `json:"last_errors"`
}

func NewRetryInfo(err ServiceError) *RetryInfo {
	return &RetryInfo{
		Attempts:   1,
		LastErrors: []ServiceError{err},
	}
}

func (ri *RetryInfo) AppendError(err ServiceError, maxErrors int) *RetryInfo {
	return &RetryInfo{
		Attempts:   ri.Attempts + 1,
		LastErrors: tailErrors(append(ri.LastErrors, err), maxErrors),
	}
}

func tailErrors(errs []ServiceError, num int) []ServiceError {
	return errs[max(len(errs)-num, 0):]
}

func updateRetryInfoHeader(headers []*sarama.RecordHeader, svcErr ServiceError) []sarama.RecordHeader {
	r := []sarama.RecordHeader{}

	lastRetryInfoIdx := -1

	// copy all the headers but the retry ones
	for i, h := range headers {
		if bytes.Equal(h.Key, retryInfoHeaderKey) {
			lastRetryInfoIdx = i
		} else {
			r = append(r, *h)
		}
	}

	var newRetryInfo *RetryInfo

	if lastRetryInfoIdx == -1 {
		// if a retry header's not been found, make a new RetryInfo
		newRetryInfo = NewRetryInfo(svcErr)
	} else {
		// if a retry header's  been found
		h := headers[lastRetryInfoIdx]

		// try unmarshalling a RetryInfo from it
		ri := &RetryInfo{}
		err := json.Unmarshal(h.Value, ri)
		if err == nil {
			// if unmarshal succeeds, append the error to it
			newRetryInfo = ri.AppendError(svcErr, 5)
		} else {
			// if unmarshal fails, make a new RetryInfo
			log.Warnf("[KSR] error: failed to unmarshal retry info header, making a new one: %v", err)
			newRetryInfo = NewRetryInfo(svcErr)
		}
	}

	// marshal the new/updated RetryInfo and append to the resulting header set
	riBytes, err := json.Marshal(newRetryInfo)
	if err == nil {
		rh := sarama.RecordHeader{
			Key:   retryInfoHeaderKey,
			Value: riBytes,
		}
		r = append(r, rh)
	} else {
		log.Warnf("[KSR] error: failed to marshal retry info header: %v", err)
	}

	return r
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
