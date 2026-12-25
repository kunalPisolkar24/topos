package config

import "time"

const (
	defaultPort             = 8095
	defaultDrain            = 5 * time.Second
	defaultJobTimeout       = 30 * time.Second
	defaultBatchLimit       = 1000
	defaultOutboxBatchLimit = 100
	defaultOutboxClaimLease = 30 * time.Second
	maxBatchLimit           = 10000
	minCredentialChars      = 16
	defaultOTelName         = "scheduler"
	defaultOTelVersion      = "dev"
	defaultSampleRatio      = 1.0
	defaultLogLevel         = "info"
)
