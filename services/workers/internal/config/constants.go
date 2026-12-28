package config

import "time"

const (
	defaultPort        = 8096
	defaultDrain       = 5 * time.Second
	minCredentialChars = 16

	defaultKafkaAuth           = "plain"
	defaultKafkaDLQTopic       = "posts-dlq"
	defaultKafkaGroupID        = "workers"
	defaultKafkaProcessTimeout = 120 * time.Second
	defaultKafkaMaxAttempts    = 3
	defaultKafkaRetryBackoff   = 1 * time.Second

	kafkaAuthPlain     = "plain"
	kafkaAuthIAM       = "iam"
	defaultOTelName    = "workers"
	defaultOTelVersion = "dev"
	defaultSampleRatio = 1.0
	defaultLogLevel    = "info"
)
