package config

import "time"

const (
	defaultPort       = 8095
	defaultDrain      = 5 * time.Second
	defaultJobTimeout = 30 * time.Second
	defaultLogLevel   = "info"

	defaultSessionCleanupBatchLimit = 1000
	defaultOutboxBatchLimit         = 100
	defaultOutboxClaimLease         = 2 * time.Minute
	defaultPostsPartitions          = 2
	defaultUserInteractedPartitions = 4
	defaultKafkaAuth                = "plain"
	maxBatchLimit                   = 10000

	kafkaAuthPlain = "plain"
	kafkaAuthIAM   = "iam"
)
