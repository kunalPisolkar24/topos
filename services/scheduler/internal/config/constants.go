package config

import "time"

const (
	defaultPort                   = 8095
	defaultDrain                  = 5 * time.Second
	defaultJobTimeout             = 30 * time.Second
	defaultPaymentBatchTimeout    = 90 * time.Second
	defaultBatchLimit             = 1000
	defaultPaymentBatchLimit      = 100
	defaultPaymentEventsOlderThan = 168 * time.Hour
	defaultPaymentBatchLease      = 120 * time.Second
	maxBatchLimit                 = 10000
	minCredentialChars            = 16
	defaultOTelName               = "scheduler"
	defaultOTelVersion            = "dev"
	defaultSampleRatio            = 1.0
	defaultLogLevel               = "info"
)
