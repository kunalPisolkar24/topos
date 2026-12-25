package config

import "time"

const (
	defaultPort        = 8096
	defaultDrain       = 5 * time.Second
	defaultPollWait    = 20 * time.Second
	defaultPollBatch   = 10
	defaultIngest      = 30 * time.Second
	minCredentialChars = 16
	defaultOTelName    = "workers"
	defaultOTelVersion = "dev"
	defaultSampleRatio = 1.0
	defaultLogLevel    = "info"
)
