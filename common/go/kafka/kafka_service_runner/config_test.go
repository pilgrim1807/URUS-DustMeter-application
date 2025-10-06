package kafka_service_runner

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestConfigValidation(t *testing.T) {
	r := require.New(t)

	cases := []struct {
		cfg    Config
		expErr string
	}{
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in"},
				AllowRetries:     true,
				TopicRetry:       "retry",
				AllowDLQ:         true,
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 10,
				BatchInterval:    1 * time.Second,
			},
			expErr: "",
		},
		{
			cfg: Config{
				ServiceName:      "",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in"},
				AllowRetries:     true,
				TopicRetry:       "retry",
				AllowDLQ:         true,
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 10,
				BatchInterval:    1 * time.Second,
			},
			expErr: "service name must not be empty",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in"},
				AllowRetries:     true,
				TopicRetry:       "retry",
				AllowDLQ:         true,
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 10,
				BatchInterval:    1 * time.Second,
			},
			expErr: "at least one kafka addr must be provided",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{},
				AllowRetries:     true,
				TopicRetry:       "retry",
				AllowDLQ:         true,
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 10,
				BatchInterval:    1 * time.Second,
			},
			expErr: "'in' topic names must not be empty",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in"},
				AllowRetries:     true,
				TopicRetry:       "",
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 10,
				BatchInterval:    1 * time.Second,
			},
			expErr: "'retry' topic name must not be empty if AllowRetries is enabled",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in"},
				AllowRetries:     false,
				TopicRetry:       "",
				AllowDLQ:         true,
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 10,
				BatchInterval:    1 * time.Second,
			},
			expErr: "",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in"},
				AllowRetries:     false,
				TopicRetry:       "retry",
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 10,
				BatchInterval:    1 * time.Second,
			},
			expErr: "'retry' topic name is set but AllowRetries is disabled",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in"},
				AllowRetries:     true,
				TopicRetry:       "retry",
				AllowDLQ:         true,
				TopicDLQ:         "",
				ProcessingDelay:  0,
				BatchMaxMessages: 10,
				BatchInterval:    1 * time.Second,
			},
			expErr: "'dlq' topic name must not be empty if AllowDLQ is enabled",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in"},
				AllowRetries:     true,
				TopicRetry:       "retry",
				AllowDLQ:         false,
				TopicDLQ:         "",
				ProcessingDelay:  0,
				BatchMaxMessages: 10,
				BatchInterval:    1 * time.Second,
			},
			expErr: "",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in"},
				AllowRetries:     true,
				TopicRetry:       "retry",
				AllowDLQ:         false,
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 10,
				BatchInterval:    1 * time.Second,
			},
			expErr: "'dlq' topic name is set but AllowDLQ is disabled",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in"},
				AllowRetries:     true,
				TopicRetry:       "retry",
				AllowDLQ:         true,
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 0,
				BatchInterval:    1 * time.Second,
			},
			expErr: "BatchMaxMessages must be > 0",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in"},
				AllowRetries:     true,
				TopicRetry:       "retry",
				AllowDLQ:         true,
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 10,
				BatchInterval:    0 * time.Second,
			},
			expErr: "BatchInterval must be > 0 if BatchMaxMessages > 1",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in"},
				AllowRetries:     true,
				TopicRetry:       "retry",
				AllowDLQ:         true,
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 1,
				BatchInterval:    0 * time.Second,
			},
			expErr: "",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in", "in2"},
				AllowRetries:     true,
				TopicRetry:       "retry",
				AllowDLQ:         false,
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 1,
				BatchInterval:    0 * time.Second,
			},
			expErr: "AllowRetries being true is not currently supported when there're multiple input topics",
		},
		{
			cfg: Config{
				ServiceName:      "svc1",
				KafkaAddrs:       []string{"k1"},
				ConsumerGroupID:  "hello-grp",
				TopicIn:          []string{"in", "in2"},
				AllowRetries:     false,
				TopicRetry:       "retry",
				AllowDLQ:         true,
				TopicDLQ:         "dlq",
				ProcessingDelay:  0,
				BatchMaxMessages: 1,
				BatchInterval:    0 * time.Second,
			},
			expErr: "AllowDLQ being true is not currently supported when there're multiple input topics",
		},
	}

	for _, tc := range cases {
		err := tc.cfg.Validate()

		if tc.expErr != "" {
			r.EqualError(tc.cfg.Validate(), tc.expErr, "exp err: %v", tc.expErr)
		} else {
			r.NoError(err, "err: %v")
		}
	}
}
