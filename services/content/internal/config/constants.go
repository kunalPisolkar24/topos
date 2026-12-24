package config

import "time"

const (
	defaultPort               = 8091
	defaultDrain              = 10 * time.Second
	minCredentialChars        = 16
	defaultQueryTimeout       = 3 * time.Second
	defaultLockTTL            = 10 * time.Second
	lockTTLSlack              = time.Second
	defaultRateLimitReadMax   = 600
	defaultRateLimitCreateMax = 10
	defaultRateLimitWriteMax  = 60
	defaultLogLevel           = "info"

	defaultMongoDatabase               = "content_db"
	defaultMongoMaxPoolSize            = 10
	defaultMongoMinPoolSize            = 2
	defaultMongoMaxConnIdleTime        = 30 * time.Minute
	defaultMongoConnectTimeout         = 5 * time.Second
	defaultMongoServerSelectionTimeout = 5 * time.Second
	defaultRedisPoolSize               = 10
	defaultRedisMinIdleConns           = 2
	defaultRedisConnMaxIdleTime        = 30 * time.Minute
	defaultRedisPoolTimeout            = 4 * time.Second
	defaultRedisDialTimeout            = 5 * time.Second
	defaultRedisReadTimeout            = 3 * time.Second
	defaultRedisWriteTimeout           = 3 * time.Second
)
