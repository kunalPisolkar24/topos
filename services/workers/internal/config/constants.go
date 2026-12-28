package config

import "time"

const (
	defaultPort  = 8096
	defaultDrain = 5 * time.Second

	defaultKafkaAuth                  = "plain"
	defaultKafkaDLQTopic              = "posts-dlq"
	defaultKafkaGroupID               = "workers"
	defaultKafkaUserInteractedGroupID = "workers-user-interacted"
	defaultKafkaProcessTimeout        = 120 * time.Second
	defaultKafkaMaxAttempts           = 3
	defaultKafkaRetryBackoff          = 1 * time.Second

	kafkaAuthPlain     = "plain"
	kafkaAuthIAM       = "iam"
	defaultOTelName    = "workers"
	defaultOTelVersion = "dev"
	defaultSampleRatio = 1.0
	defaultLogLevel    = "info"
)
