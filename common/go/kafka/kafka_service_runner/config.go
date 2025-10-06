package kafka_service_runner

import (
	"fmt"
	"strings"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	ServiceName      string        `envconfig:"KSR_SERVICE_NAME" required:"true"`
	KafkaAddrs       []string      `envconfig:"KSR_KAFKA_ADDRS" required:"true"`
	ConsumerGroupID  string        `envconfig:"KSR_CONSUMER_GROUP_ID" required:"true"`
	TopicIn          []string      `envconfig:"KSR_TOPIC_IN" required:"true"`
	AllowRetries     bool          `envconfig:"KSR_ALLOW_RETRIES" required:"true"`
	TopicRetry       string        `envconfig:"KSR_TOPIC_RETRY"`
	AllowDLQ         bool          `envconfig:"KSR_ALLOW_DLQ" required:"true"`
	TopicDLQ         string        `envconfig:"KSR_TOPIC_DLQ"`
	StartFromNewest  bool          `envconfig:"KSR_START_FROM_NEWEST"`
	ProcessingDelay  time.Duration `envconfig:"KSR_PROCESSING_DELAY"`
	BatchInterval    time.Duration `envconfig:"KSR_BATCH_INTERVAL"`
	BatchMaxMessages int           `envconfig:"KSR_BATCH_MAX_MESSAGES"`
	NoAcksMode       bool          `envconfig:"KSR_NO_ACKS_MODE"`
	SkipNilMessages  bool          `envconfig:"KSR_SKIP_NIL_MESSAGES" default:"true"`
}

func ConfigFromEnv(prefix string) (Config, error) {
	var cfg Config
	if err := envconfig.Process(prefix, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	if strings.TrimSpace(c.ServiceName) == "" {
		return fmt.Errorf("service name must not be empty")
	}

	if len(c.KafkaAddrs) == 0 {
		return fmt.Errorf("at least one kafka addr must be provided")
	}

	if len(c.TopicIn) == 0 {
		return fmt.Errorf("'in' topic names must not be empty")
	}

	if len(c.TopicIn) > 1 && c.AllowRetries {
		return fmt.Errorf("AllowRetries being true is not currently supported when there're multiple input topics")
	}

	if len(c.TopicIn) > 1 && c.AllowDLQ {
		return fmt.Errorf("AllowDLQ being true is not currently supported when there're multiple input topics")
	}

	if c.AllowRetries && strings.TrimSpace(c.TopicRetry) == "" {
		return fmt.Errorf("'retry' topic name must not be empty if AllowRetries is enabled")
	}

	if !c.AllowRetries && strings.TrimSpace(c.TopicRetry) != "" {
		return fmt.Errorf("'retry' topic name is set but AllowRetries is disabled")
	}

	if c.AllowDLQ && strings.TrimSpace(c.TopicDLQ) == "" {
		return fmt.Errorf("'dlq' topic name must not be empty if AllowDLQ is enabled")
	}

	if !c.AllowDLQ && strings.TrimSpace(c.TopicDLQ) != "" {
		return fmt.Errorf("'dlq' topic name is set but AllowDLQ is disabled")
	}

	if c.BatchMaxMessages <= 0 {
		return fmt.Errorf("BatchMaxMessages must be > 0")
	}

	if c.BatchMaxMessages > 1 && c.BatchInterval <= time.Duration(0) {
		return fmt.Errorf("BatchInterval must be > 0 if BatchMaxMessages > 1")
	}

	return nil
}
